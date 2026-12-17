import AVFoundation
import UIKit

private final class PreviewView: UIView, AVCapturePhotoCaptureDelegate, AVCaptureMetadataOutputObjectsDelegate {
    override class var layerClass: AnyClass { AVCaptureVideoPreviewLayer.self }
    let session = AVCaptureSession()
    let output = AVCapturePhotoOutput()
    var waiting: PluginReply?
    var id = 0
    var front = false
    // formats are the codes the app reads: Options.Formats.
    var formats: Set<String> = []
    // seen is when each code in view was last read: one is told as it comes into view.
    var seen: [String: CFTimeInterval] = [:]

    func start(codes: Bool) {
        (layer as! AVCaptureVideoPreviewLayer).session = session
        (layer as! AVCaptureVideoPreviewLayer).videoGravity = .resizeAspectFill
        AVCaptureDevice.requestAccess(for: .video) { granted in
            guard granted else { return }
            guard let d = self.device, let input = try? AVCaptureDeviceInput(device: d) else { return }
            self.session.beginConfiguration()
            if self.session.canAddInput(input) { self.session.addInput(input) }
            if self.session.canAddOutput(self.output) { self.session.addOutput(self.output) }
            if codes {
                let m = AVCaptureMetadataOutput()
                if self.session.canAddOutput(m) {
                    self.session.addOutput(m)
                    // The types it reads can be set once it is in the session.
                    let types = Set(self.formats.compactMap { PreviewView.typeOf[$0] })
                    m.metadataObjectTypes = m.availableMetadataObjectTypes.filter { types.contains($0) }
                    m.setMetadataObjectsDelegate(self, queue: .main)
                }
            }
            self.session.commitConfiguration()
            // The session has chosen the camera's format by now, which resets its zoom.
            if codes, !self.formats.contains("qr") { self.prepareForBarcodes(d) }
            DispatchQueue.global(qos: .userInitiated).async { self.session.startRunning() }
        }
    }

    // prepareForBarcodes zooms in until a barcode fills the preview from where the lens focuses:
    // the wide lens of recent iPhones focuses no closer than 20 cm or so, where a barcode at 1x is
    // too small to read, and nearer it is a blur.
    private func prepareForBarcodes(_ d: AVCaptureDevice) {
        do {
            try d.lockForConfiguration()
        } catch {
            NSLog("mygo: camera: cannot set up for barcodes: %@", error.localizedDescription)
            return
        }
        defer { d.unlockForConfiguration() }
        if d.isFocusModeSupported(.continuousAutoFocus) { d.focusMode = .continuousAutoFocus }
        if d.isAutoFocusRangeRestrictionSupported { d.autoFocusRangeRestriction = .near }
        // The nearest focus in millimeters, or -1 when the lens does not say.
        let nearest = Double(d.minimumFocusDistance)
        guard nearest > 0 else { return }
        let size = CMVideoFormatDescriptionGetDimensions(d.activeFormat.formatDescription)
        // The field of view is across the sensor's long side, which a portrait screen has upright.
        let long = 2 * nearest * tan(Double(d.activeFormat.videoFieldOfView) * .pi / 360)
        let across = long * Double(size.height) / Double(size.width)
        d.videoZoomFactor = min(max(CGFloat(across / PreviewView.barcodeView), 1), d.maxAvailableVideoZoomFactor)
    }

    // barcodeView is the width in millimeters that shows across a portrait screen at the nearest
    // focus: a small retail barcode, 30 mm wide, over 60% of it.
    static let barcodeView = 50.0

    // typeOf is the metadata object read for each format. UPC-A is read as EAN-13, as iOS
    // reports it.
    static let typeOf: [String: AVMetadataObject.ObjectType] = [
        "qr": .qr, "ean13": .ean13, "ean8": .ean8, "upca": .ean13, "upce": .upce,
    ]
    // formatOf is the format of each type read.
    static let formatOf: [AVMetadataObject.ObjectType: String] = [.qr: "qr", .ean13: "ean13", .ean8: "ean8", .upce: "upce"]

    // device is the camera the preview shows, if the phone has one.
    var device: AVCaptureDevice? {
        AVCaptureDevice.default(.builtInWideAngleCamera, for: .video, position: front ? .front : .back)
    }

    func stop() {
        DispatchQueue.global(qos: .userInitiated).async { self.session.stopRunning() }
    }

    func metadataOutput(_ o: AVCaptureMetadataOutput, didOutput objects: [AVMetadataObject], from c: AVCaptureConnection) {
        let now = CACurrentMediaTime()
        // A code unread for a second has left the view.
        seen = seen.filter { now - $0.value <= 1 }
        for case let code as AVMetadataMachineReadableCodeObject in objects {
            guard var text = code.stringValue, var format = PreviewView.formatOf[code.type] else { continue }
            // A UPC-A code is an EAN-13 code starting with 0, which iOS reports so.
            if format == "ean13", text.count == 13, text.hasPrefix("0"), formats.contains("upca") {
                format = "upca"
                text.removeFirst()
            } else if format == "ean13", !formats.contains("ean13") {
                continue
            }
            guard seen.updateValue(now, forKey: text) == nil else { continue }
            PluginHost.emit("camera", "code", ["id": id, "text": text, "format": format])
        }
    }

    func photoOutput(_ o: AVCapturePhotoOutput, didFinishProcessingPhoto photo: AVCapturePhoto, error: Error?) {
        guard let reply = waiting else { return }
        waiting = nil
        guard let data = photo.fileDataRepresentation() else {
            reply(.failure(PluginFailure("Failed", error?.localizedDescription ?? "no photo")))
            return
        }
        let path = NSTemporaryDirectory() + UUID().uuidString + ".jpg"
        do {
            try data.write(to: URL(fileURLWithPath: path))
            reply(.success(["path": path]))
        } catch {
            reply(.failure(PluginFailure("Failed", error.localizedDescription)))
        }
    }
}

final class CameraPlugin: MyGoPlugin {
    private var views: [Int: PreviewView] = [:]

    init() {
        PluginHost.registerView("camera") { [weak self] id, args in
            let v = PreviewView()
            v.id = id
            v.front = args["front"] as? Bool ?? false
            v.formats = Set(args["formats"] as? [String] ?? ["qr"])
            self?.views[id] = v
            v.start(codes: args["codes"] as? Bool ?? false)
            return v
        }
    }

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        guard let id = args["id"] as? Int, let v = views[id] else {
            return reply(.failure(PluginFailure("NoView")))
        }
        switch method {
        case "takePhoto":
            guard !v.session.outputs.isEmpty, v.session.isRunning else {
                return reply(.failure(PluginFailure("NoCamera", "the camera is not running")))
            }
            v.waiting = reply
            v.output.capturePhoto(with: AVCapturePhotoSettings(), delegate: v)
        case "setTorch":
            guard let d = v.device, d.hasTorch else {
                return reply(.failure(PluginFailure("Unsupported")))
            }
            guard v.session.isRunning else {
                return reply(.failure(PluginFailure("NoCamera", "the camera is not running")))
            }
            do {
                try d.lockForConfiguration()
                defer { d.unlockForConfiguration() }
                if args["on"] as? Bool ?? false {
                    try d.setTorchModeOn(level: AVCaptureDevice.maxAvailableTorchLevel)
                } else {
                    d.torchMode = .off
                }
                reply(.success(nil))
            } catch {
                reply(.failure(PluginFailure("Failed", error.localizedDescription)))
            }
        case "dispose":
            v.stop()
            views[id] = nil
            reply(.success(nil))
        default:
            reply(.failure(PluginFailure("NoMethod", method)))
        }
    }
}
