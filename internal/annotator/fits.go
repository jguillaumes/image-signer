package annotator

/*
// CFITSIO operations preserve the HDU structure when replacing image data.
#cgo pkg-config: cfitsio
#include <fitsio.h>
#include <stdlib.h>
#include <stdio.h>
#include <string.h>

static void image_signer_error(int status, char *message, size_t message_size) {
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
	int close_status = 0;
	fits_close_file(file, &close_status);
	if (*status == 0)
		*status = close_status;
}

static int image_signer_info(const char *path, int *hdu_number, long *width, long *height, char *message, size_t message_size) {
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
		fits_movabs_hdu(file, hdu, &hdu_type, &status);
		if (status != 0 || hdu_type != IMAGE_HDU)
			continue;
		fits_get_img_dim(file, &dimensions, &status);
		if (status != 0 || dimensions != 2)
			continue;
		long axes[2] = {0, 0};
		fits_get_img_size(file, 2, axes, &status);
		if (status == 0 && axes[0] > 0 && axes[1] > 0) {
			*hdu_number = hdu;
			*width = axes[0];
			*height = axes[1];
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

static int image_signer_write(const char *input, const char *output, int hdu_number, LONGLONG pixel_count, double *pixels, char *message, size_t message_size) {
	fitsfile *source = NULL;
	fitsfile *result = NULL;
	int status = 0;
	int hdu_type = 0;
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
	"unsafe"
)

func readFITSPixels(path string) (int, int, int, []float64, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	message := make([]C.char, 256)
	var hduNumber C.int
	var width, height C.long
	if status := C.image_signer_info(cPath, &hduNumber, &width, &height, &message[0], C.size_t(len(message))); status != 0 {
		return 0, 0, 0, nil, fmt.Errorf("inspect FITS image: %s", C.GoString(&message[0]))
	}
	if int64(width) > int64(maxInt())/int64(height) {
		return 0, 0, 0, nil, errors.New("FITS image dimensions are too large")
	}
	pixelCount := int(width) * int(height)
	pixels := make([]float64, pixelCount)
	if status := C.image_signer_read(cPath, hduNumber, C.LONGLONG(pixelCount), (*C.double)(unsafe.Pointer(&pixels[0])), &message[0], C.size_t(len(message))); status != 0 {
		return 0, 0, 0, nil, fmt.Errorf("read FITS image: %s", C.GoString(&message[0]))
	}
	return int(width), int(height), int(hduNumber), pixels, nil
}

func annotateFITS(input, output string, cfg Config) error {
	width, height, hduNumber, pixels, err := readFITSPixels(input)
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

	return writeNewOutput(output, func(temporaryPath string) error {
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

func maxInt() int {
	return int(^uint(0) >> 1)
}
