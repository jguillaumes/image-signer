Image Signer for Linux x86_64
=============================

This archive contains the Image Signer executable, this guide, and a copy of
the project LICENSE. The official CI tarball is built on Debian 12 and targets
Debian 12 or a newer compatible x86_64 Linux distribution. Locally built
tarballs may require glibc and runtime libraries as new as the build system.
The application requires Qt 6 Widgets, Qt's platform plugins, and the
CFITSIO shared library at runtime.

Install the runtime dependencies using your distribution's package manager:

Debian 12 / Ubuntu 24.04 or newer:
  sudo apt update
  sudo apt install libqt6widgets6 qt6-qpa-plugins libcfitsio10

Fedora:
  sudo dnf install qt6-qtbase-gui cfitsio

Arch Linux:
  sudo pacman -S qt6-base cfitsio

openSUSE:
  sudo zypper install libQt6Widgets6 libcfitsio10

Extract the archive, then start the application:

  tar -xzf ImageSigner-<version>-linux-amd64.tar.gz
  cd image-signer-linux-amd64
  ./image-signer

If the application reports a missing shared library, install the package
providing that library with your distribution's package manager. On
distributions older than Debian 12, use the Flatpak build instead.
