// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "ImageSigner",
    platforms: [
        .macOS(.v13)
    ],
    products: [
        .executable(name: "ImageSigner", targets: ["ImageSigner"])
    ],
    targets: [
        .systemLibrary(
            name: "CFITSIO",
            path: "Sources/CFITSIO",
            pkgConfig: "cfitsio",
            providers: [.brew(["cfitsio"])]
        ),
        .target(
            name: "CFitsBridge",
            dependencies: ["CFITSIO"],
            path: "Sources/CFitsBridge"
        ),
        .executableTarget(
            name: "ImageSigner",
            dependencies: ["CFitsBridge"],
            path: "ImageSigner"
        ),
        .testTarget(
            name: "ImageSignerTests",
            dependencies: ["ImageSigner"],
            path: "ImageSignerTests"
        )
    ]
)
