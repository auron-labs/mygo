// Text inputs marked for autofill: each is a real UITextField under the
// surface, showing through a hole ui paints in the input's content box, so
// iOS sees a username and a password field together and offers saved
// logins.

import UIKit

/// An input marked for autofill, as Go's PlaceAutofill encodes it.
struct AutofillFieldSpec {
    var id = 0
    var node = 0
    var multiline = false
    var secure = false
    var keyboard = ""
    var returnKey = ""
    var capitalize = ""
    var autocorrect = ""
    var autofill = ""
    var value = ""
    var placeholder = ""
    var label = ""
    var disabled = false
    var focused = false
    var show = 0
    var seq = 0
    var opacity: CGFloat = 1
    var frame = CGRect.zero
    var clip = CGRect.zero
    var covers: [CGRect] = []
    var textColor = UIColor.black
    var placeholderColor = UIColor.gray
    var caretColor = UIColor.blue
    var background = UIColor.clear
    var fontSize: CGFloat = 17
    var fontWeight = 400
    var align: NSTextAlignment = .left

    static func decode(_ bytes: [UInt8]) -> [AutofillFieldSpec] {
        var out: [AutofillFieldSpec] = []
        bytes.withUnsafeBytes { raw in
            var r = WireReader(raw)
            while r.at < raw.count {
                var f = AutofillFieldSpec()
                f.id = r.int()
                f.node = r.int()
                f.multiline = r.bool()
                f.secure = r.bool()
                f.keyboard = r.string()
                f.returnKey = r.string()
                f.capitalize = r.string()
                f.autocorrect = r.string()
                f.autofill = r.string()
                f.value = r.string()
                f.placeholder = r.string()
                f.label = r.string()
                f.disabled = r.bool()
                f.focused = r.bool()
                f.show = r.int()
                f.seq = r.int()
                f.opacity = CGFloat(r.float())
                f.frame = readRect(&r)
                f.clip = readRect(&r)
                let n = max(0, r.int())
                f.covers.reserveCapacity(n)
                for _ in 0..<n { f.covers.append(readRect(&r)) }
                f.textColor = readColor(&r)
                f.placeholderColor = readColor(&r)
                f.caretColor = readColor(&r)
                f.background = readColor(&r)
                f.fontSize = CGFloat(r.float())
                f.fontWeight = r.int()
                switch r.int() {
                case 1: f.align = .center
                case 2: f.align = .right
                default: f.align = .left
                }
                out.append(f)
            }
        }
        return out
    }
}

private func readRect(_ r: inout WireReader) -> CGRect {
    let x = CGFloat(r.float()), y = CGFloat(r.float())
    let w = CGFloat(r.float()), h = CGFloat(r.float())
    return CGRect(x: x, y: y, width: w, height: h)
}

private func readColor(_ r: inout WireReader) -> UIColor {
    let red = r.int(), green = r.int(), blue = r.int(), alpha = r.int()
    return UIColor(red: CGFloat(red) / 255, green: CGFloat(green) / 255,
                   blue: CGFloat(blue) / 255, alpha: CGFloat(alpha) / 255)
}

private func autofillFontWeight(_ weight: Int) -> UIFont.Weight {
    switch weight {
    case ..<150: return .ultraLight
    case ..<250: return .thin
    case ..<350: return .light
    case ..<450: return .regular
    case ..<550: return .medium
    case ..<650: return .semibold
    case ..<750: return .bold
    case ..<850: return .heavy
    default: return .black
    }
}

/// A marked input's real text field. Touches on it reach this field only
/// while it is the first responder; otherwise the surface takes them, so
/// ui focuses it and drags starting on it still scroll.
final class AutofillField: UITextField, UITextFieldDelegate {
    weak var manager: AutofillFields?
    var fieldID = 0
    var node = 0
    // The host's last edit sequence number for this field, the snapshot's
    // Show last seen, and whether the previous snapshot focused it.
    var seq = 0
    var lastShow = 0
    var prevFocused = false
    var endedEditing = false
    var lastText = ""
    // fixFirstEdit intercepts the first edit after turning secure while
    // focused: UIKit clears the text on that key, so we apply it ourselves.
    var fixFirstEdit = false
    // programmaticFocus marks a becomeFirstResponder that reconcileFocus
    // asked for, whose delegate call must not echo the focus back to Go.
    var programmaticFocus = false
    var updating = false
    var covers: [CGRect] = []
    var clipBox = CGRect.zero
    var frameBox = CGRect.zero

    init(manager: AutofillFields) {
        self.manager = manager
        super.init(frame: .zero)
        delegate = self
        borderStyle = .none
        backgroundColor = .clear
        adjustsFontForContentSizeCategory = false
        addTarget(self, action: #selector(editingChanged), for: .editingChanged)
    }

    required init?(coder: NSCoder) { fatalError() }

    override func didMoveToWindow() {
        super.didMoveToWindow()
        // A first snapshot with focus can arrive before the field is in a
        // window, when becomeFirstResponder() fails; try again now.
        if window != nil { manager?.retryFocus(self) }
    }

    // The content box already leaves room for the element's padding.
    override func textRect(forBounds bounds: CGRect) -> CGRect {
        let r = super.textRect(forBounds: bounds)
        return CGRect(x: bounds.minX, y: r.minY, width: bounds.width, height: r.height)
    }

    override func editingRect(forBounds bounds: CGRect) -> CGRect {
        let r = super.editingRect(forBounds: bounds)
        return CGRect(x: bounds.minX, y: r.minY, width: bounds.width, height: r.height)
    }

    override func placeholderRect(forBounds bounds: CGRect) -> CGRect {
        let r = super.placeholderRect(forBounds: bounds)
        return CGRect(x: bounds.minX, y: r.minY, width: bounds.width, height: r.height)
    }

    @objc private func editingChanged() { manager?.changed(self) }

    func textFieldDidBeginEditing(_ textField: UITextField) { manager?.beganEditing(self) }

    func textFieldDidEndEditing(_ textField: UITextField) { manager?.endedEditing(self) }

    func textFieldDidChangeSelection(_ textField: UITextField) { manager?.changed(self) }

    func textFieldShouldReturn(_ textField: UITextField) -> Bool {
        manager?.submit(self)
        return false
    }

    func textField(_ textField: UITextField, shouldChangeCharactersIn range: NSRange, replacementString string: String) -> Bool {
        guard fixFirstEdit else { return true }
        fixFirstEdit = false
        guard let current = text else { return true }
        let ns = current as NSString
        guard range.location != NSNotFound, range.location <= ns.length,
              range.location + range.length <= ns.length else { return true }
        let updated = ns.replacingCharacters(in: range, with: string)
        text = updated
        let at = min(range.location + (string as NSString).length, (updated as NSString).length)
        if let p = position(from: beginningOfDocument, offset: at) {
            selectedTextRange = textRange(from: p, to: p)
        }
        manager?.changed(self)
        return false
    }

    func setTextKeepingSelection(_ s: String) {
        guard text != s else { return }
        let sel = selectedTextRange
        let a = sel.map { offset(from: beginningOfDocument, to: $0.start) }
        let b = sel.map { offset(from: beginningOfDocument, to: $0.end) }
        text = s
        let n = (s as NSString).length
        if let a = a, let b = b,
           let p = position(from: beginningOfDocument, offset: min(min(a, b), n)),
           let q = position(from: beginningOfDocument, offset: min(max(a, b), n)) {
            selectedTextRange = textRange(from: p, to: q)
        }
    }
}

/// The marked inputs of one surface, reconciled by ID from Go's snapshots.
final class AutofillFields {
    private weak var surface: SurfaceWindow?
    private struct Entry {
        let clip: UIView
        let field: AutofillField
    }
    private var entries: [Int: Entry] = [:]
    private var order: [Int] = []

    func attach(_ surface: SurfaceWindow) { self.surface = surface }

    var firstResponderField: AutofillField? {
        for id in order {
            if let f = entries[id]?.field, f.isFirstResponder { return f }
        }
        return nil
    }

    func set(_ bytes: [UInt8]) {
        guard let surface = surface else { return }
        let specs = AutofillFieldSpec.decode(bytes)
        var seen = Set<Int>()
        for spec in specs {
            seen.insert(spec.id)
            let entry: Entry
            if let e = entries[spec.id] {
                entry = e
            } else {
                let clip = UIView()
                clip.clipsToBounds = true
                let field = AutofillField(manager: self)
                field.fieldID = spec.id
                // Go keeps this input's last edit sequence across the field's
                // removal and recreation, so start from it rather than 0.
                field.seq = spec.seq
                clip.addSubview(field)
                surface.autofillContainer.addSubview(clip)
                entry = Entry(clip: clip, field: field)
                entries[spec.id] = entry
                order.append(spec.id)
            }
            let clip = entry.clip
            let field = entry.field
            field.updating = true
            field.node = spec.node
            field.covers = spec.covers
            field.clipBox = spec.clip
            field.frameBox = spec.frame
            clip.backgroundColor = spec.background
            clip.alpha = max(0, min(1, spec.opacity))
            clip.frame = spec.clip
            field.frame = spec.frame.offsetBy(dx: -spec.clip.minX, dy: -spec.clip.minY)
            field.isEnabled = !spec.disabled
            field.textAlignment = spec.align
            field.textColor = spec.textColor
            field.tintColor = spec.caretColor
            field.accessibilityLabel = spec.label.isEmpty ? spec.placeholder : spec.label
            let kb = autofillKeyboardType(spec.keyboard)
            let ret = autofillReturnKeyType(spec.returnKey)
            field.keyboardType = kb
            field.returnKeyType = ret
            field.autocapitalizationType = autofillCapitalization(spec.capitalize, keyboard: kb, secure: spec.secure)
            let correct = autofillAutocorrection(spec.autocorrect, secure: spec.secure)
            field.autocorrectionType = correct
            field.spellCheckingType = correct == .no ? .no : .default
            let font = UIFont.systemFont(ofSize: spec.fontSize, weight: autofillFontWeight(spec.fontWeight))
            field.font = font
            if spec.placeholder.isEmpty {
                field.attributedPlaceholder = nil
                field.placeholder = nil
            } else {
                field.attributedPlaceholder = NSAttributedString(string: spec.placeholder, attributes: [
                    .foregroundColor: spec.placeholderColor,
                    .font: font,
                ])
            }
            if field.isSecureTextEntry != spec.secure {
                let oldText = field.text ?? ""
                let oldSel = field.selectedTextRange
                let focused = field.isFirstResponder
                field.isSecureTextEntry = spec.secure
                // UIKit shifts the caret and may clear the text on the
                // next key after turning secure: restore both, and apply
                // that first edit ourselves.
                field.text = oldText
                if let oldSel = oldSel { field.selectedTextRange = oldSel }
                field.fixFirstEdit = focused && spec.secure
            }
            // Keep the password's content type in both states.
            field.textContentType = autofillContentType(spec.autofill)
            if spec.seq >= field.seq {
                // A snapshot must not wipe an input method's composition: its
                // value is reconciled once the composition commits.
                if field.markedTextRange == nil {
                    if field.text != spec.value {
                        field.setTextKeepingSelection(spec.value)
                    }
                    field.lastText = field.text ?? ""
                }
            }
            field.updating = false
        }
        for id in order where !seen.contains(id) {
            guard let e = entries.removeValue(forKey: id) else { continue }
            e.field.manager = nil
            e.field.delegate = nil
            if e.field.isFirstResponder { e.field.resignFirstResponder() }
            e.clip.removeFromSuperview()
        }
        order.removeAll { !seen.contains($0) }
        reconcileFocus(specs)
    }

    private func reconcileFocus(_ specs: [AutofillFieldSpec]) {
        let focusedSpec = specs.first(where: { $0.focused })
        if let fs = focusedSpec, let e = entries[fs.id], !fs.disabled {
            let field = e.field
            let newly = !field.prevFocused
            let showChanged = fs.show != field.lastShow
            if !field.isFirstResponder && (newly || showChanged || !field.endedEditing) {
                field.programmaticFocus = true
                if !field.becomeFirstResponder() { field.programmaticFocus = false }
            }
        } else {
            // Resign only when the snapshot has no focused entry, never
            // because the scene went inactive (AutoFill and Face ID sheets
            // do that while filling).
            for e in entries.values where e.field.isFirstResponder {
                e.field.resignFirstResponder()
            }
        }
        for spec in specs {
            guard let e = entries[spec.id] else { continue }
            e.field.prevFocused = spec.focused
            e.field.lastShow = spec.show
        }
    }

    func retryFocus(_ field: AutofillField) {
        guard surface != nil, field.window != nil, field.prevFocused, !field.endedEditing,
              field.isEnabled, !field.isFirstResponder else { return }
        field.programmaticFocus = true
        if !field.becomeFirstResponder() { field.programmaticFocus = false }
    }

    func beganEditing(_ field: AutofillField) {
        field.endedEditing = false
        if field.programmaticFocus {
            field.programmaticFocus = false
            return
        }
        guard let surface = surface else { return }
        Go.send(Event.autofillFocused(id: surface.id, field: field.fieldID))
    }

    func endedEditing(_ field: AutofillField) {
        field.endedEditing = true
        field.fixFirstEdit = false
        changed(field)
    }

    func submit(_ field: AutofillField) {
        guard let surface = surface else { return }
        Go.send(Event.autofillSubmit(id: surface.id, field: field.fieldID))
    }

    func changed(_ field: AutofillField) {
        guard let surface = surface else { return }
        if field.updating || field.markedTextRange != nil { return }
        guard let text = field.text, text != field.lastText else { return }
        field.seq += 1
        let seq = field.seq
        let reply = Go.answer(Event.autofillEdited(id: surface.id, field: field.fieldID, text: text, seq: seq)) {
            AutofillEditedReply(&$0).text
        }
        let result = reply ?? text
        if result != field.text {
            field.setTextKeepingSelection(result)
        }
        field.lastText = field.text ?? ""
    }

    func field(at p: CGPoint) -> AutofillField? {
        for id in order.reversed() {
            guard let e = entries[id] else { continue }
            let f = e.field
            let clip = f.clipBox
            if clip.width <= 0 || clip.height <= 0 || !clip.contains(p) { continue }
            if e.clip.alpha <= 0 { continue }
            if f.covers.contains(where: { $0.contains(p) }) { continue }
            return f
        }
        return nil
    }

    func accessibility(_ elements: [Any]) -> [Any] {
        guard !entries.isEmpty else { return elements }
        var byNode: [Int: AutofillField] = [:]
        for e in entries.values {
            // A clipped-away field stays for first responder and the
            // snapshot, not for VoiceOver, unless it keeps the focus.
            let clip = e.field.clipBox
            if (clip.width <= 0 || clip.height <= 0) && !e.field.isFirstResponder { continue }
            byNode[e.field.node] = e.field
        }
        return elements.map { el in
            if let a = el as? AccessElement, let f = byNode[a.node] {
                if let label = a.accessibilityLabel, !label.isEmpty { f.accessibilityLabel = label }
                if let hint = a.accessibilityHint, !hint.isEmpty { f.accessibilityHint = hint }
                return f
            }
            return el
        }
    }

    func removeAll() {
        for (_, e) in entries {
            e.field.manager = nil
            e.field.delegate = nil
            if e.field.isFirstResponder { e.field.resignFirstResponder() }
            e.clip.removeFromSuperview()
        }
        entries.removeAll()
        order.removeAll()
    }
}
