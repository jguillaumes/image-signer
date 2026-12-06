package annotator

/*
// CFITSIO operations preserve the HDU structure when replacing image data.
// The C helpers keep CFITSIO's pointer-based API on the C side; Go allocates
// buffers and turns any returned status into a normal Go error.
#cgo pkg-config: cfitsio
#include <fitsio.h>
#include <stdlib.h>
#include <stdio.h>
#include <string.h>

static void image_signer_error(int status, char *message, size_t message_size) {
	// Turn CFITSIO's numeric status into a message Go can return to the user.
	if (status == 0) {
		message[0] = '\0';
		return;
	}
	char status_message[FLEN_STATUS];
	fits_get_errstatus(status, status_message);
	snprintf(message, message_size, "%s", status_message);
}

static void image_signer_close(fitsfile *file, int *status) {
	if (file == NULL)
		return;
	// Preserve the original failure, but report a close failure if there was none.
	int close_status = 0;
	fits_close_file(file, &close_status);
	if (*status == 0)
		*status = close_status;
}

static int image_signer_is_bayer_hdu(fitsfile *file) {
	static const char *keys[] = {
		"BAYERPAT", "BAYER", "BAYERTYP", "CFAPAT", "CFATYPE", "CFA"
	};
	for (size_t i = 0; i < sizeof(keys) / sizeof(keys[0]); i++) {
		char value[FLEN_VALUE] = {0};
		int status = 0;
		if (fits_read_key(file, TSTRING, keys[i], value, NULL, &status) == 0) {
			fits_clear_errmsg();
			return 1;
		}
		fits_clear_errmsg();
	}
	return 0;
}

static int image_signer_info(const char *path, int *hdu_number, long *width, long *height, long *depth, char *message, size_t message_size) {
	// Use the first non-empty 2D image or 3D RGB/image-cube HDU for annotation.
	fitsfile *file = NULL;
	int status = 0;
	if (fits_open_file(&file, path, READONLY, &status)) {
		image_signer_error(status, message, message_size);
		return status;
	}

	int hdu_count = 0;
	fits_get_num_hdus(file, &hdu_count, &status);
	int found = 0;
	for (int hdu = 1; status == 0 && hdu <= hdu_count; hdu++) {
		int hdu_type = 0;
		int dimensions = 0;
		int hdu_status = 0;
		fits_movabs_hdu(file, hdu, &hdu_type, &hdu_status);
		if (hdu_status != 0) {
			fits_clear_errmsg();
			continue;
		}
		if (hdu_type != IMAGE_HDU && hdu_type != BINARY_TBL)
			continue;
		fits_get_img_dim(file, &dimensions, &hdu_status);
		if (hdu_status != 0) {
			fits_clear_errmsg();
			continue;
		}
		long axes[6] = {0, 0, 0, 0, 0, 0};
		int axes_to_read = dimensions > 6 ? 6 : dimensions;
		fits_get_img_size(file, axes_to_read, axes, &hdu_status);
		if (hdu_status != 0) {
			fits_clear_errmsg();
			continue;
		}
		if (dimensions == 2 && image_signer_is_bayer_hdu(file)) {
			snprintf(message, message_size, "2D FITS Bayer-pattern (CFA) images are not supported");
			image_signer_close(file, &status);
			return -1;
		}
		if ((dimensions == 2 || dimensions == 3) && axes[0] > 0 && axes[1] > 0 &&
			(dimensions == 2 || axes[2] > 0)) {
			*hdu_number = hdu;
			*width = axes[0];
			*height = axes[1];
			*depth = dimensions == 3 ? axes[2] : 1;
			if (*depth <= 0)
				continue;
			found = 1;
			break;
		}
	}

	if (status == 0 && !found) {
		snprintf(message, message_size, "no non-empty 2D image HDU found");
		image_signer_close(file, &status);
		return -1;
	}
	image_signer_close(file, &status);
	image_signer_error(status, message, message_size);
	return status;
}

static int image_signer_read(const char *path, int hdu_number, LONGLONG pixel_count, double *pixels, char *message, size_t message_size) {
	// Read pixel values as doubles so the Go overlay can blend with any FITS numeric type.
	fitsfile *file = NULL;
	int status = 0;
	int hdu_type = 0;
	fits_open_file(&file, path, READONLY, &status);
	if (status == 0)
		fits_movabs_hdu(file, hdu_number, &hdu_type, &status);
	if (status == 0)
		fits_read_img(file, TDOUBLE, 1, pixel_count, NULL, pixels, NULL, &status);
	image_signer_close(file, &status);
	image_signer_error(status, message, message_size);
	return status;
}

static void image_signer_read_string_key(fitsfile *file, const char *key, char *value, size_t value_size) {
	if (value[0] != '\0')
		return;
	// Do not replace a value found earlier in another HDU.
	int status = 0;
	char key_value[FLEN_VALUE];
	if (fits_read_key(file, TSTRING, key, key_value, NULL, &status) == 0)
		snprintf(value, value_size, "%s", key_value);
	else
		fits_clear_errmsg();
}

static void image_signer_read_exposure_key(fitsfile *file, const char *key, char *value, size_t value_size) {
	if (value[0] != '\0')
		return;
	// Exposure values are displayed as seconds, regardless of the source keyword.
	int status = 0;
	double seconds = 0;
	if (fits_read_key(file, TDOUBLE, key, &seconds, NULL, &status) == 0)
		snprintf(value, value_size, "%.6g s", seconds);
	else
		fits_clear_errmsg();
}

static void image_signer_read_double_key(fitsfile *file, const char *key, double *value, int *found) {
	if (*found)
		return;
	int status = 0;
	if (fits_read_key(file, TDOUBLE, key, value, NULL, &status) == 0)
		*found = 1;
	else
		fits_clear_errmsg();
}

static int image_signer_read_metadata(
	const char *path,
	char *date_time, size_t date_time_size,
	char *location, size_t location_size,
	char *instrument, size_t instrument_size,
	char *exposure, size_t exposure_size,
	char *author, size_t author_size,
	char *copyright, size_t copyright_size,
	char *message, size_t message_size
) {
	// Search all headers. Each helper keeps the first matching keyword it finds.
	fitsfile *file = NULL;
	int status = 0;
	if (fits_open_file(&file, path, READONLY, &status)) {
		image_signer_error(status, message, message_size);
		return status;
	}

	int hdu_count = 0;
	fits_get_num_hdus(file, &hdu_count, &status);
	char date_obs[FLEN_VALUE] = {0};
	char date[FLEN_VALUE] = {0};
	char instrument_name[FLEN_VALUE] = {0};
	char telescope[FLEN_VALUE] = {0};
	char exposure_time[FLEN_VALUE] = {0};
	char exposure_fallback[FLEN_VALUE] = {0};
	char observer[FLEN_VALUE] = {0};
	char author_name[FLEN_VALUE] = {0};
	char copyright_text[FLEN_VALUE] = {0};
	char location_name[FLEN_VALUE] = {0};
	double latitude = 0;
	double longitude = 0;
	double stack_count = 0;
	double exposure_seconds = 0;
	int has_latitude = 0;
	int has_longitude = 0;
	int has_stack_count = 0;
	int has_exposure_seconds = 0;
	for (int hdu = 1; status == 0 && hdu <= hdu_count; hdu++) {
		int hdu_type = 0;
		fits_movabs_hdu(file, hdu, &hdu_type, &status);
		if (status != 0)
			break;
		image_signer_read_string_key(file, "DATE-OBS", date_obs, sizeof(date_obs));
		image_signer_read_string_key(file, "DATE", date, sizeof(date));
		image_signer_read_string_key(file, "INSTRUME", instrument_name, sizeof(instrument_name));
		image_signer_read_string_key(file, "TELESCOP", telescope, sizeof(telescope));
		image_signer_read_exposure_key(file, "EXPTIME", exposure_time, sizeof(exposure_time));
		image_signer_read_exposure_key(file, "EXPOSURE", exposure_fallback, sizeof(exposure_fallback));
		image_signer_read_double_key(file, "NSTACK", &stack_count, &has_stack_count);
		image_signer_read_double_key(file, "EXPTIME", &exposure_seconds, &has_exposure_seconds);
		image_signer_read_string_key(file, "OBSERVER", observer, sizeof(observer));
		image_signer_read_string_key(file, "AUTHOR", author_name, sizeof(author_name));
		image_signer_read_string_key(file, "COPYRIGHT", copyright_text, sizeof(copyright_text));
		image_signer_read_string_key(file, "OBSERVAT", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "OBSERVATORY", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "SITENAME", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "LOCATION", location_name, sizeof(location_name));
		image_signer_read_double_key(file, "SITELAT", &latitude, &has_latitude);
		image_signer_read_double_key(file, "LATITUDE", &latitude, &has_latitude);
		image_signer_read_double_key(file, "OBSGEO-B", &latitude, &has_latitude);
		image_signer_read_double_key(file, "SITELONG", &longitude, &has_longitude);
		image_signer_read_double_key(file, "LONGITUD", &longitude, &has_longitude);
		image_signer_read_double_key(file, "OBSGEO-L", &longitude, &has_longitude);
	}
	image_signer_close(file, &status);
	if (status == 0) {
		snprintf(date_time, date_time_size, "%s", date_obs[0] != '\0' ? date_obs : date);
		if (location_name[0] != '\0')
			snprintf(location, location_size, "%s", location_name);
		else if (has_latitude && has_longitude)
			snprintf(location, location_size, "%.6g deg lat, %.6g deg lon", latitude, longitude);
		else if (has_latitude)
			snprintf(location, location_size, "%.6g deg lat", latitude);
		else if (has_longitude)
			snprintf(location, location_size, "%.6g deg lon", longitude);
		snprintf(instrument, instrument_size, "%s", instrument_name[0] != '\0' ? instrument_name : telescope);
		if (has_stack_count && has_exposure_seconds && stack_count > 0 && exposure_seconds > 0)
			snprintf(exposure, exposure_size, "%.6g subs of %.6g seconds", stack_count, exposure_seconds);
		else
			snprintf(exposure, exposure_size, "%s", exposure_time[0] != '\0' ? exposure_time : exposure_fallback);
		snprintf(author, author_size, "%s", observer[0] != '\0' ? observer : author_name);
		snprintf(copyright, copyright_size, "%s", copyright_text);
	}
	image_signer_error(status, message, message_size);
	return status;
}

static int image_signer_write(const char *input, const char *output, int hdu_number, LONGLONG pixel_count, double *pixels, char *message, size_t message_size) {
	// Copy every HDU, replace only the chosen image data, then update its checksum.
	fitsfile *source = NULL;
	fitsfile *result = NULL;
	int status = 0;
	int hdu_type = 0;
	// CFITSIO's leading ! means overwrite the staged temporary file if it exists.
	char *overwrite_path = malloc(strlen(output) + 2);
	if (overwrite_path == NULL) {
		snprintf(message, message_size, "out of memory");
		return -1;
	}
	overwrite_path[0] = '!';
	strcpy(overwrite_path + 1, output);

	fits_open_file(&source, input, READONLY, &status);
	if (status == 0)
		fits_create_file(&result, overwrite_path, &status);
	if (status == 0)
		fits_copy_file(source, result, 1, 1, 1, &status);
	if (status == 0)
		fits_movabs_hdu(result, hdu_number, &hdu_type, &status);
	if (status == 0)
		fits_write_img(result, TDOUBLE, 1, pixel_count, pixels, &status);
	if (status == 0)
		fits_write_chksum(result, &status);
	image_signer_close(source, &status);
	image_signer_close(result, &status);
	free(overwrite_path);
	image_signer_error(status, message, message_size);
	return status;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

// readFITSPixels locates a 2D image HDU and returns its pixels as a Go float64 slice.
func readFITSPixels(path string) (int, int, int, int, []float64, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	message := make([]C.char, 256)
	var hduNumber C.int
	var width, height, depth C.long
	if status := C.image_signer_info(cPath, &hduNumber, &width, &height, &depth, &message[0], C.size_t(len(message))); status != 0 {
		return 0, 0, 0, 0, nil, fmt.Errorf("inspect FITS image: %s", C.GoString(&message[0]))
	}
	if int64(width) > int64(maxInt())/int64(height) {
		return 0, 0, 0, 0, nil, errors.New("FITS image dimensions are too large")
	}
	sliceCount := int(width) * int(height)
	if depth > 0 && int64(sliceCount) > int64(maxInt())/int64(depth) {
		return 0, 0, 0, 0, nil, errors.New("FITS image dimensions are too large")
	}
	pixelCount := sliceCount * int(depth)
	pixels := make([]float64, pixelCount)
	if status := C.image_signer_read(cPath, hduNumber, C.LONGLONG(pixelCount), (*C.double)(unsafe.Pointer(&pixels[0])), &message[0], C.size_t(len(message))); status != 0 {
		return 0, 0, 0, 0, nil, fmt.Errorf("read FITS image: %s", C.GoString(&message[0]))
	}
	return int(width), int(height), int(depth), int(hduNumber), pixels, nil
}

// annotateFITS blends the overlay into one HDU, then copies the FITS file with
// the updated pixels while preserving its other HDUs and headers.
func annotateFITS(input, output string, cfg Config) error {
	width, height, _, hduNumber, pixels, err := readFITSPixels(input)
	if err != nil {
		return err
	}
	overlay, placement, err := makeOverlay(width, height, cfg)
	if err != nil {
		return err
	}
	if err := blendFitPixels(pixels, width, height, overlay, placement); err != nil {
		return err
	}

	return writeNewOutput(output, cfg.Overwrite, func(temporaryPath string) error {
		cInput := C.CString(input)
		defer C.free(unsafe.Pointer(cInput))
		cOutput := C.CString(temporaryPath)
		defer C.free(unsafe.Pointer(cOutput))
		message := make([]C.char, 256)
		if status := C.image_signer_write(
			cInput,
			cOutput,
			C.int(hduNumber),
			C.LONGLONG(len(pixels)),
			(*C.double)(unsafe.Pointer(&pixels[0])),
			&message[0],
			C.size_t(len(message)),
		); status != 0 {
			return fmt.Errorf("write FITS output: %s", C.GoString(&message[0]))
		}
		return nil
	})
}

// readFITSMeta asks CFITSIO to collect supported values from the FITS headers.
func readFITSMeta(path string) (Metadata, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	dateTime := make([]C.char, 256)
	location := make([]C.char, 256)
	instrument := make([]C.char, 256)
	exposure := make([]C.char, 256)
	author := make([]C.char, 256)
	copyright := make([]C.char, 256)
	message := make([]C.char, 256)
	if status := C.image_signer_read_metadata(
		cPath,
		&dateTime[0], C.size_t(len(dateTime)),
		&location[0], C.size_t(len(location)),
		&instrument[0], C.size_t(len(instrument)),
		&exposure[0], C.size_t(len(exposure)),
		&author[0], C.size_t(len(author)),
		&copyright[0], C.size_t(len(copyright)),
		&message[0], C.size_t(len(message)),
	); status != 0 {
		return Metadata{}, fmt.Errorf("read FITS metadata: %s", C.GoString(&message[0]))
	}
	return Metadata{
		DateTime:   strings.TrimSpace(C.GoString(&dateTime[0])),
		Location:   strings.TrimSpace(C.GoString(&location[0])),
		Instrument: strings.TrimSpace(C.GoString(&instrument[0])),
		Exposure:   strings.TrimSpace(C.GoString(&exposure[0])),
		Author:     strings.TrimSpace(C.GoString(&author[0])),
		Copyright:  strings.TrimSpace(C.GoString(&copyright[0])),
	}, nil
}

// maxInt returns the largest int so image dimensions can be checked before allocation.
func maxInt() int {
	return int(^uint(0) >> 1)
}
