#include <QSettings>
#include <QString>

#include <cstdlib>
#include <cstring>

// Keep each QString alive for the QSettings call that borrows it as a string view.
extern "C" char* image_signer_qsettings_value_string(void* handle, const char* key, const char* fallback) {
	auto* settings = static_cast<QSettings*>(handle);
	const QString value = settings->value(QString::fromUtf8(key), QString::fromUtf8(fallback)).toString();
	const QByteArray utf8 = value.toUtf8();
	auto* result = static_cast<char*>(std::malloc(static_cast<size_t>(utf8.size()) + 1));
	if (result == nullptr) {
		return nullptr;
	}
	std::memcpy(result, utf8.constData(), static_cast<size_t>(utf8.size()));
	result[utf8.size()] = '\0';
	return result;
}

extern "C" int image_signer_qsettings_value_int(void* handle, const char* key, int fallback) {
	auto* settings = static_cast<QSettings*>(handle);
	bool ok = false;
	const int value = settings->value(QString::fromUtf8(key), fallback).toInt(&ok);
	return ok ? value : fallback;
}

extern "C" void image_signer_qsettings_set_value_string(void* handle, const char* key, const char* value) {
	auto* settings = static_cast<QSettings*>(handle);
	settings->setValue(QString::fromUtf8(key), QString::fromUtf8(value));
}

extern "C" void image_signer_qsettings_set_value_int(void* handle, const char* key, int value) {
	auto* settings = static_cast<QSettings*>(handle);
	settings->setValue(QString::fromUtf8(key), value);
}
