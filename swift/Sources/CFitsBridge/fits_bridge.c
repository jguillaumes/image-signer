#include "fits_bridge.h"

#include <fitsio.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>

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

// ROWORDER = 'TOP-DOWN' marks files whose first stored row is the top of the image.
static int image_signer_is_top_down_hdu(fitsfile *file) {
	char value[FLEN_VALUE] = {0};
	int status = 0;
	int top_down = 0;
	if (fits_read_key(file, TSTRING, "ROWORDER", value, NULL, &status) == 0)
		top_down = strncasecmp(value, "TOP", 3) == 0;
	fits_clear_errmsg();
	return top_down;
}

int image_signer_info(const char *path, int *hdu_number, long *width, long *height, long *depth,
                      int *top_down, char *message, size_t message_size) {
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
			*top_down = image_signer_is_top_down_hdu(file);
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

int image_signer_read(const char *path, int hdu_number, long long pixel_count, float *pixels,
                      char *message, size_t message_size) {
	fitsfile *file = NULL;
	int status = 0;
	int hdu_type = 0;
	fits_open_file(&file, path, READONLY, &status);
	if (status == 0)
		fits_movabs_hdu(file, hdu_number, &hdu_type, &status);
	if (status == 0)
		fits_read_img(file, TFLOAT, 1, pixel_count, NULL, pixels, NULL, &status);
	image_signer_close(file, &status);
	image_signer_error(status, message, message_size);
	return status;
}

static void image_signer_read_string_key(fitsfile *file, const char *key, char *value, size_t value_size) {
	if (value[0] != '\0')
		return;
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
	int status = 0;
	double seconds = 0;
	if (fits_read_key(file, TDOUBLE, key, &seconds, NULL, &status) == 0) {
		snprintf(value, value_size, "%.6g s", seconds);
		return;
	}
	fits_clear_errmsg();
	// Some writers store numeric keywords as quoted strings; try TSTRING and parse.
	status = 0;
	char str_value[FLEN_VALUE] = {0};
	if (fits_read_key(file, TSTRING, key, str_value, NULL, &status) == 0) {
		char *end = NULL;
		double parsed = strtod(str_value, &end);
		if (end != str_value && parsed > 0)
			snprintf(value, value_size, "%.6g s", parsed);
	} else {
		fits_clear_errmsg();
	}
}

static void image_signer_read_double_key(fitsfile *file, const char *key, double *value, int *found) {
	if (*found)
		return;
	int status = 0;
	if (fits_read_key(file, TDOUBLE, key, value, NULL, &status) == 0) {
		*found = 1;
		return;
	}
	fits_clear_errmsg();
	// Some writers store numeric keywords as quoted strings; try TSTRING and parse.
	status = 0;
	char str_value[FLEN_VALUE] = {0};
	if (fits_read_key(file, TSTRING, key, str_value, NULL, &status) == 0) {
		char *end = NULL;
		double parsed = strtod(str_value, &end);
		if (end != str_value) {
			*value = parsed;
			*found = 1;
		}
	} else {
		fits_clear_errmsg();
	}
}

int image_signer_read_metadata_full(
	const char *path,
	char *date_time, size_t date_time_size,
	char *location, size_t location_size,
	char *instrument, size_t instrument_size,
	char *exposure, size_t exposure_size,
	char *author, size_t author_size,
	char *copyright, size_t copyright_size,
	double *exp_time_seconds, int *has_exp_time,
	double *n_stack, int *has_n_stack,
	double *latitude, int *has_latitude,
	double *longitude, int *has_longitude,
	char *message, size_t message_size
) {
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
		image_signer_read_double_key(file, "NSTACK", n_stack, has_n_stack);
		image_signer_read_double_key(file, "EXPTIME", exp_time_seconds, has_exp_time);
		image_signer_read_string_key(file, "OBSERVER", observer, sizeof(observer));
		image_signer_read_string_key(file, "AUTHOR", author_name, sizeof(author_name));
		image_signer_read_string_key(file, "COPYRIGHT", copyright_text, sizeof(copyright_text));
		image_signer_read_string_key(file, "OBSERVAT", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "OBSERVATORY", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "SITENAME", location_name, sizeof(location_name));
		image_signer_read_string_key(file, "LOCATION", location_name, sizeof(location_name));
		image_signer_read_double_key(file, "SITELAT", latitude, has_latitude);
		image_signer_read_double_key(file, "LATITUDE", latitude, has_latitude);
		image_signer_read_double_key(file, "OBSGEO-B", latitude, has_latitude);
		image_signer_read_double_key(file, "SITELONG", longitude, has_longitude);
		image_signer_read_double_key(file, "LONGITUD", longitude, has_longitude);
		image_signer_read_double_key(file, "OBSGEO-L", longitude, has_longitude);
	}
	image_signer_close(file, &status);
	if (status == 0) {
		snprintf(date_time, date_time_size, "%s", date_obs[0] != '\0' ? date_obs : date);
		if (location_name[0] != '\0')
			snprintf(location, location_size, "%s", location_name);
		else if (*has_latitude && *has_longitude)
			snprintf(location, location_size, "%.6g deg lat, %.6g deg lon", *latitude, *longitude);
		else if (*has_latitude)
			snprintf(location, location_size, "%.6g deg lat", *latitude);
		else if (*has_longitude)
			snprintf(location, location_size, "%.6g deg lon", *longitude);
		snprintf(instrument, instrument_size, "%s", instrument_name[0] != '\0' ? instrument_name : telescope);
		if (*has_n_stack && *has_exp_time && *n_stack > 0 && *exp_time_seconds > 0)
			snprintf(exposure, exposure_size, "%.6g subs of %.6g seconds", *n_stack, *exp_time_seconds);
		else
			snprintf(exposure, exposure_size, "%s", exposure_time[0] != '\0' ? exposure_time : exposure_fallback);
		snprintf(author, author_size, "%s", observer[0] != '\0' ? observer : author_name);
		snprintf(copyright, copyright_size, "%s", copyright_text);
	}
	image_signer_error(status, message, message_size);
	return status;
}
