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
        .executableTarget(
            name: "ImageSigner",
            dependencies: [],
            path: "ImageSigner"
        ),
        .testTarget(
            name: "ImageSignerTests",
            dependencies: ["ImageSigner"],
            path: "ImageSignerTests"
        )
    ]
)
