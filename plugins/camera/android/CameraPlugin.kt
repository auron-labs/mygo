package dev.mygo

import android.Manifest
import android.content.Context
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraMetadata
import android.os.SystemClock
import android.util.Size
import androidx.annotation.OptIn
import androidx.camera.camera2.interop.Camera2CameraInfo
import androidx.camera.camera2.interop.ExperimentalCamera2Interop
import androidx.camera.core.Camera
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
import androidx.camera.core.Preview
import androidx.camera.core.UseCase
import androidx.camera.core.resolutionselector.ResolutionSelector
import androidx.camera.core.resolutionselector.ResolutionStrategy
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.core.content.ContextCompat
import androidx.lifecycle.LifecycleOwner
import com.google.zxing.BarcodeFormat
import com.google.zxing.BinaryBitmap
import com.google.zxing.DecodeHintType
import com.google.zxing.LuminanceSource
import com.google.zxing.MultiFormatReader
import com.google.zxing.PlanarYUVLuminanceSource
import com.google.zxing.ReaderException
import com.google.zxing.Result
import com.google.zxing.common.HybridBinarizer
import com.google.zxing.multi.qrcode.QRCodeMultiReader
import org.json.JSONObject
import java.io.File
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

class CameraPlugin : MyGoPlugin {
    private class Cam(val id: Long, val view: PreviewView) {
        val capture = ImageCapture.Builder().build()
        var useCases: Array<UseCase> = emptyArray()
        var camera: Camera? = null
        var bound = false
        var disposed = false
        var error = "the camera is not running"
        // The thread reading QR codes, while the app asks for them.
        var codes: ExecutorService? = null
        // When each code in view was last read: one is told as it comes into view.
        val seen = HashMap<String, Long>()
    }

    private val cams = HashMap<Long, Cam>()

    init {
        PluginHost.registerView("camera") { context, id, args ->
            val v = PreviewView(context)
            // A texture, for it to show under the surface that draws over it.
            v.implementationMode = PreviewView.ImplementationMode.COMPATIBLE
            val c = Cam(id, v)
            cams[id] = c
            val formats = args.optJSONArray("formats")?.let { a -> (0 until a.length()).map { a.getString(it) } } ?: listOf("qr")
            start(c, args.optBoolean("front"), args.optBoolean("codes"), formats.toSet())
            v
        }
    }

    private fun start(c: Cam, front: Boolean, codes: Boolean, formats: Set<String>) {
        PluginHost.requestPermissions(arrayOf(Manifest.permission.CAMERA)) { granted ->
            if (c.disposed) {
                return@requestPermissions
            }
            if (!granted) {
                c.error = "the app may not use the camera"
                return@requestPermissions
            }
            val ctx = PluginHost.context
            val future = ProcessCameraProvider.getInstance(ctx)
            future.addListener({
                if (c.disposed) {
                    return@addListener
                }
                val owner = PluginHost.activity as? LifecycleOwner
                if (owner == null) {
                    c.error = "no window to show the camera in"
                    return@addListener
                }
                val preview = Preview.Builder().build().also { it.surfaceProvider = c.view.surfaceProvider }
                val which = if (front) CameraSelector.DEFAULT_FRONT_CAMERA else CameraSelector.DEFAULT_BACK_CAMERA
                val cases = mutableListOf<UseCase>(preview, c.capture)
                if (codes) cases += codeReader(c, formats)
                c.useCases = cases.toTypedArray()
                runCatching {
                    val camera = future.get().bindToLifecycle(owner, which, *c.useCases)
                    c.camera = camera
                    c.bound = true
                    if (codes && "qr" !in formats) zoomToBarcodes(camera)
                }.onFailure {
                    c.error = it.toString()
                    android.util.Log.e("mygo", "camera: $it")
                }
            }, ContextCompat.getMainExecutor(ctx))
        }
    }

    /**
     * Zooms in until a barcode fills the preview from where the lens focuses, as on iOS: nearer it
     * is a blur, and at 1x it can be too small to read.
     */
    @OptIn(ExperimentalCamera2Interop::class)
    private fun zoomToBarcodes(camera: Camera) {
        val info = Camera2CameraInfo.from(camera.cameraInfo)
        // The nearest focus in diopters, which only a calibrated lens tells. 0 is a fixed focus.
        val calibration = info.getCameraCharacteristic(CameraCharacteristics.LENS_INFO_FOCUS_DISTANCE_CALIBRATION)
        if (calibration == null || calibration == CameraMetadata.LENS_INFO_FOCUS_DISTANCE_CALIBRATION_UNCALIBRATED) return
        val nearest = info.getCameraCharacteristic(CameraCharacteristics.LENS_INFO_MINIMUM_FOCUS_DISTANCE) ?: return
        val sensor = info.getCameraCharacteristic(CameraCharacteristics.SENSOR_INFO_PHYSICAL_SIZE) ?: return
        val focal = info.getCameraCharacteristic(CameraCharacteristics.LENS_INFO_AVAILABLE_FOCAL_LENGTHS)?.firstOrNull() ?: return
        val most = camera.cameraInfo.zoomState.value?.maxZoomRatio ?: return
        if (nearest <= 0) return
        // The millimeters that show across a portrait screen, which is the sensor's short side.
        val across = 1000 / nearest * minOf(sensor.width, sensor.height) / focal
        camera.cameraControl.setZoomRatio((across / BARCODE_VIEW).coerceAtLeast(1f).coerceAtMost(most))
    }

    /**
     * Reads the codes in the camera's frames, from their luminance, as they come: every QR code in a
     * frame, as iOS's metadata output reads them, not only the first one found, and a barcode a frame.
     */
    private fun codeReader(c: Cam, formats: Set<String>): ImageAnalysis {
        val qr = if ("qr" in formats) QRCodeMultiReader() else null
        val barcodes = formats.mapNotNull { linear[it] }
        val linearReader = if (barcodes.isEmpty()) null else MultiFormatReader().apply {
            setHints(mapOf(DecodeHintType.POSSIBLE_FORMATS to barcodes, DecodeHintType.TRY_HARDER to true))
        }
        val builder = ImageAnalysis.Builder().setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
        if (linearReader != null) {
            // CameraX's 640x480 leaves a barcode's thinnest bars under a pixel until it nearly fills the frame.
            builder.setResolutionSelector(ResolutionSelector.Builder().setResolutionStrategy(
                ResolutionStrategy(Size(1440, 1080), ResolutionStrategy.FALLBACK_RULE_CLOSEST_LOWER_THEN_HIGHER)).build())
        }
        val analysis = builder.build()
        val thread = Executors.newSingleThreadExecutor()
        c.codes = thread
        analysis.setAnalyzer(thread) { image ->
            image.use {
                // The first plane of YUV_420_888 is the luminance, rowStride bytes a row.
                val y = it.planes[0]
                val bytes = ByteArray(y.buffer.remaining()).also { b -> y.buffer.get(b) }
                val rows = (bytes.size + y.rowStride - 1) / y.rowStride
                val source = PlanarYUVLuminanceSource(bytes, y.rowStride, rows, 0, 0, it.width, it.height, false)
                val now = SystemClock.elapsedRealtime()
                // A code unread for a second has left the view.
                c.seen.values.removeAll { now - it > 1000 }
                val results = mutableListOf<Result>()
                if (qr != null) {
                    try {
                        results += qr.decodeMultiple(BinaryBitmap(HybridBinarizer(source)))
                    } catch (e: ReaderException) {
                    } finally {
                        qr.reset()
                    }
                }
                if (linearReader != null) {
                    // ZXing reads barcodes along rows: one across a portrait screen runs down the
                    // sensor's frame, which is read turned a quarter. The pixels' noise hides the bars
                    // of a large code out of focus, which half the size evens out.
                    val turned = quarterTurn(bytes, y.rowStride, it.width, it.height)
                    val found = decode(linearReader, luminance(turned, it.height, it.width))
                        ?: decode(linearReader, luminance(half(turned, it.height, it.width), it.height / 2, it.width / 2))
                        ?: decode(linearReader, source)
                    if (found != null) results += found
                }
                for (r in results) {
                    val text = r.text ?: continue
                    val format = names[r.barcodeFormat] ?: continue
                    if (c.seen.put(text, now) == null) {
                        PluginHost.emit("camera", "code", JSONObject().put("id", c.id).put("text", text).put("format", format))
                    }
                }
            }
        }
        return analysis
    }

    private fun decode(reader: MultiFormatReader, source: LuminanceSource): Result? =
        try {
            reader.decodeWithState(BinaryBitmap(HybridBinarizer(source)))
        } catch (e: ReaderException) {
            null
        } finally {
            reader.reset()
        }

    /** The luminance of a width by height frame, turned a quarter clockwise. */
    private fun quarterTurn(bytes: ByteArray, stride: Int, width: Int, height: Int): ByteArray {
        val out = ByteArray(width * height)
        for (row in 0 until height) {
            for (col in 0 until width) {
                out[col * height + height - 1 - row] = bytes[row * stride + col]
            }
        }
        return out
    }

    /** The luminance of a width by height frame at half its size, each pixel the mean of four. */
    private fun half(bytes: ByteArray, width: Int, height: Int): ByteArray {
        val w = width / 2
        val out = ByteArray(w * (height / 2))
        for (row in 0 until height / 2) {
            for (col in 0 until w) {
                val i = 2 * (row * width + col)
                val sum = (bytes[i].toInt() and 0xff) + (bytes[i + 1].toInt() and 0xff) +
                    (bytes[i + width].toInt() and 0xff) + (bytes[i + width + 1].toInt() and 0xff)
                out[row * w + col] = (sum / 4).toByte()
            }
        }
        return out
    }

    private fun luminance(bytes: ByteArray, width: Int, height: Int): LuminanceSource =
        PlanarYUVLuminanceSource(bytes, width, height, 0, 0, width, height, false)

    private companion object {
        // The width in millimeters that shows across a portrait screen at the nearest focus: a small
        // retail barcode, 30 mm wide, over 60% of it.
        const val BARCODE_VIEW = 50f

        // The barcodes of Options.Formats, which MultiFormatReader reads. With EAN-13 and UPC-A
        // both, an EAN-13 code starting with 0 is told as UPC-A, as on iOS.
        val linear = mapOf(
            "ean13" to BarcodeFormat.EAN_13,
            "ean8" to BarcodeFormat.EAN_8,
            "upca" to BarcodeFormat.UPC_A,
            "upce" to BarcodeFormat.UPC_E,
        )
        val names = mapOf(BarcodeFormat.QR_CODE to "qr") + linear.entries.associate { (k, v) -> v to k }
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val id = args.optLong("id")
        val c = cams[id]
        if (c == null) {
            reply.failure(PluginFailure("NoView"))
            return
        }
        when (method) {
            "takePhoto" -> {
                if (!c.bound) {
                    reply.failure(PluginFailure("NoCamera", c.error))
                    return
                }
                val ctx = PluginHost.context
                val f = File(ctx.cacheDir, "${System.nanoTime()}.jpg")
                c.capture.takePicture(ImageCapture.OutputFileOptions.Builder(f).build(), ContextCompat.getMainExecutor(ctx),
                    object : ImageCapture.OnImageSavedCallback {
                        override fun onImageSaved(r: ImageCapture.OutputFileResults) = reply.success(JSONObject().put("path", f.absolutePath))
                        override fun onError(e: ImageCaptureException) = reply.failure(PluginFailure("Failed", e.toString()))
                    })
            }
            "setTorch" -> {
                val camera = c.camera
                if (!c.bound || camera == null) {
                    reply.failure(PluginFailure("NoCamera", c.error))
                    return
                }
                if (!camera.cameraInfo.hasFlashUnit()) {
                    reply.failure(PluginFailure("Unsupported"))
                    return
                }
                val done = camera.cameraControl.enableTorch(args.optBoolean("on"))
                done.addListener({
                    runCatching { done.get() }
                        .onSuccess { reply.success(null) }
                        .onFailure { reply.failure(PluginFailure("Failed", it.toString())) }
                }, ContextCompat.getMainExecutor(PluginHost.context))
            }
            "dispose" -> {
                c.disposed = true
                c.bound = false
                c.camera = null
                cams.remove(id)
                if (c.useCases.isNotEmpty()) {
                    runCatching { ProcessCameraProvider.getInstance(PluginHost.context).get().unbind(*c.useCases) }
                }
                c.codes?.shutdown()
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}
