package gui

/*
#cgo pkg-config: Qt6Core
#cgo CXXFLAGS: -std=c++17
#include <stdlib.h>

char* image_signer_qsettings_value_string(void* settings, const char* key, const char* fallback);
int image_signer_qsettings_value_int(void* settings, const char* key, int fallback);
void image_signer_qsettings_set_value_string(void* settings, const char* key, const char* value);
void image_signer_qsettings_set_value_int(void* settings, const char* key, int value);
*/
import "C"

import (
	"unsafe"

	qt "github.com/mappu/miqt/qt6"
)

func qSettingsValueString(settings *qt.QSettings, key, fallback string) string {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	cFallback := C.CString(fallback)
	defer C.free(unsafe.Pointer(cFallback))

	value := C.image_signer_qsettings_value_string(settings.UnsafePointer(), cKey, cFallback)
	if value == nil {
		panic("failed to allocate a QSettings string result")
	}
	defer C.free(unsafe.Pointer(value))
	return C.GoString(value)
}

func qSettingsValueInt(settings *qt.QSettings, key string, fallback int) int {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	return int(C.image_signer_qsettings_value_int(settings.UnsafePointer(), cKey, C.int(fallback)))
}

func qSettingsSetValueString(settings *qt.QSettings, key, value string) {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	cValue := C.CString(value)
	defer C.free(unsafe.Pointer(cValue))
	C.image_signer_qsettings_set_value_string(settings.UnsafePointer(), cKey, cValue)
}

func qSettingsSetValueInt(settings *qt.QSettings, key string, value int) {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	C.image_signer_qsettings_set_value_int(settings.UnsafePointer(), cKey, C.int(value))
}
