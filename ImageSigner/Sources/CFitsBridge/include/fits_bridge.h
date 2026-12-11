#ifndef FITS_BRIDGE_H
#define FITS_BRIDGE_H

#include <stddef.h>

// Thin read-only CFITSIO helpers shared with the Go implementation's design:
// CFITSIO's pointer-based API stays on the C side and failures are reported as
// a status code plus a human-readable message.

// Finds the first non-empty 2D (or 3-plane) image HDU. top_down is set when the HDU declares
// ROWORDER = 'TOP-DOWN'.
int image_signer_info(const char *path, int *hdu_number, long *width, long *height, long *depth,
                      int *top_down, char *message, size_t message_size);

// Reads pixel_count values of the given HDU as floats (FITS order: row 0 at the bottom).
int image_signer_read(const char *path, int hdu_number, long long pixel_count, float *pixels,
                      char *message, size_t message_size);

// Reads metadata from every HDU. The has_* flags must be zero-initialised by the caller.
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
    char *message, size_t message_size);

#endif
