import ctypes
import json
import sys
import unicodedata

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("Gdk", "4.0")
from gi.repository import Gdk, Gio, Gtk

CONFIG = json.loads(r"""@config@""")

LAYERS = {
    1: (0, "Base", []),
    2: (1, "Shift", ["LFSH", "RTSH"]),
    3: (2, "Mod3", ["CAPS", "BKSL"]),
    4: (4, "Mod4", ["LSGT", "RALT"]),
    5: (3, "Shift + Mod3", ["LFSH", "RTSH", "CAPS", "BKSL"]),
    6: (6, "Mod3 + Mod4", ["CAPS", "BKSL", "LSGT", "RALT"]),
}

NAMES = {
    "BackSpace": "⌫", "Delete": "⌦", "Prior": "⇞", "Next": "⇟",
    "Home": "⇱", "End": "⇲", "Up": "↑", "Down": "↓", "Left": "←", "Right": "→",
    "Escape": "Esc", "Tab": "⇥", "ISO_Left_Tab": "⇤", "Insert": "Ins",
    "Return": "⏎", "KP_Enter": "⏎", "Undo": "↶", "Redo": "↷",
    "ISO_Level3_Shift": "M3", "ISO_Level5_Shift": "M4", "ISO_Level5_Lock": "M4L",
    "Shift_L": "⇧", "Shift_R": "⇧", "Caps_Lock": "⇪", "space": "␣",
    "nobreakspace": "⍽", "U202F": "⍽", "Multi_key": "⎄", "hyphen": "shy",
    "Control_L": "Ctrl", "Control_R": "Ctrl", "Super_L": "Super", "Super_R": "Super",
    "Alt_L": "Alt", "Meta_L": "Meta", "Menu": "Menu",
    "KP_Home": "⇱", "KP_End": "⇲", "KP_Up": "↑", "KP_Down": "↓", "KP_Left": "←",
    "KP_Right": "→", "KP_Prior": "⇞", "KP_Next": "⇟", "KP_Insert": "Ins",
    "KP_Delete": "⌦", "KP_Begin": "Beg",
}

DEAD = {
    "circumflex": "^", "grave": "`", "acute": "´", "cedilla": "¸", "tilde": "~",
    "macron": "¯", "caron": "ˇ", "abovering": "˚", "diaeresis": "¨",
    "doubleacute": "˝", "breve": "˘", "abovedot": "˙", "belowdot": ".",
    "stroke": "/", "ogonek": "˛", "hook": "ˀ", "horn": "ʼ", "belowcomma": ",",
    "abovecomma": "ʼ", "abovereversedcomma": "ʽ", "invertedbreve": "ȃ",
    "belowmacron": "_", "currency": "¤", "greek": "µ",
}

ROWS = [
    ["TLDE"] + [f"AE{i:02d}" for i in range(1, 13)] + ["BKSP"],
    ["TAB"] + [f"AD{i:02d}" for i in range(1, 13)] + ["RTRN"],
    ["CAPS"] + [f"AC{i:02d}" for i in range(1, 12)] + ["BKSL", "RTRN2"],
    ["LFSH", "LSGT"] + [f"AB{i:02d}" for i in range(1, 11)] + ["RTSH"],
    ["LCTL", "LWIN", "LALT", "SPCE", "RALT", "RWIN", "COMP", "RCTL"],
]

WIDE = {
    "BKSP": 2, "TAB": 1.5, "RTRN": 1.5, "CAPS": 1.75, "RTRN2": 1.25,
    "LFSH": 1.25, "RTSH": 2.75, "SPCE": 6.25,
    "LCTL": 1.25, "LWIN": 1.25, "LALT": 1.25, "RALT": 1.25,
    "RWIN": 1.25, "COMP": 1.25, "RCTL": 1.25,
}

NUMPAD = [
    ("NMLK", 0, 0, 1, 1), ("KPDV", 0, 1, 1, 1), ("KPMU", 0, 2, 1, 1), ("KPSU", 0, 3, 1, 1),
    ("KP7", 1, 0, 1, 1), ("KP8", 1, 1, 1, 1), ("KP9", 1, 2, 1, 1), ("KPAD", 1, 3, 1, 2),
    ("KP4", 2, 0, 1, 1), ("KP5", 2, 1, 1, 1), ("KP6", 2, 2, 1, 1),
    ("KP1", 3, 0, 1, 1), ("KP2", 3, 1, 1, 1), ("KP3", 3, 2, 1, 1), ("KPEN", 3, 3, 1, 2),
    ("KP0", 4, 0, 2, 1), ("KPDL", 4, 2, 1, 1),
]

NUMPAD_X = 15.5

HOMING = ["AC04", "AC07", "KP5"]

UNIT = 46
GAP = 5
APP_ID = "dev.milisaur.KbdLayers"


class RuleNames(ctypes.Structure):
    _fields_ = [
        (n, ctypes.c_char_p) for n in ("rules", "model", "layout", "variant", "options")
    ]


def load_keymap():
    lib = ctypes.CDLL(CONFIG["xkbcommon"])
    lib.xkb_context_new.restype = ctypes.c_void_p
    lib.xkb_keymap_new_from_names.restype = ctypes.c_void_p
    lib.xkb_keymap_new_from_names.argtypes = [
        ctypes.c_void_p,
        ctypes.POINTER(RuleNames),
        ctypes.c_int,
    ]
    lib.xkb_keymap_key_by_name.restype = ctypes.c_uint32
    lib.xkb_keymap_key_by_name.argtypes = [ctypes.c_void_p, ctypes.c_char_p]
    lib.xkb_keymap_key_get_syms_by_level.argtypes = [
        ctypes.c_void_p,
        ctypes.c_uint32,
        ctypes.c_uint32,
        ctypes.c_uint32,
        ctypes.POINTER(ctypes.POINTER(ctypes.c_uint32)),
    ]
    lib.xkb_keysym_get_name.argtypes = [
        ctypes.c_uint32,
        ctypes.c_char_p,
        ctypes.c_size_t,
    ]
    lib.xkb_keysym_to_utf8.argtypes = [
        ctypes.c_uint32,
        ctypes.c_char_p,
        ctypes.c_size_t,
    ]

    ctx = lib.xkb_context_new(0)
    names = RuleNames(
        b"evdev", b"pc105", CONFIG["layout"].encode(), CONFIG["variant"].encode(), b""
    )
    keymap = lib.xkb_keymap_new_from_names(ctx, ctypes.byref(names), 0)
    if not keymap:
        sys.exit(f"cannot compile keymap {CONFIG['layout']}({CONFIG['variant']})")
    return lib, keymap


def keysym(lib, keymap, key, level):
    code = lib.xkb_keymap_key_by_name(keymap, key.encode())
    syms = ctypes.POINTER(ctypes.c_uint32)()
    if (
        not code
        or lib.xkb_keymap_key_get_syms_by_level(
            keymap, code, 0, level, ctypes.byref(syms)
        )
        < 1
    ):
        return None
    return syms[0]


def label(lib, sym):
    if not sym:
        return "", "empty"
    buf = ctypes.create_string_buffer(64)
    lib.xkb_keysym_get_name(sym, buf, 64)
    name = buf.value.decode()
    if name in NAMES:
        return NAMES[name], "control"
    if name.startswith("dead_"):
        return DEAD.get(name[5:], name[5:8]), "dead"
    lib.xkb_keysym_to_utf8(sym, buf, 64)
    text = buf.value.decode(errors="replace")
    if not text or not text.isprintable():
        return name[:3], "control"
    if any(unicodedata.combining(c) for c in text):
        return "◌" + text, "dead"
    return text, "char"


def rgba(color, alpha):
    h = color.lstrip("#")
    r, g, b = (int(h[i:i + 2], 16) for i in (0, 2, 4))
    return f"rgba({r}, {g}, {b}, {alpha})"


def layout():
    keys = []
    for r, row in enumerate(ROWS):
        x = 0
        for key in row:
            w = WIDE.get(key, 1)
            main = key[:2] in ("AE", "AD", "AC", "AB") or key == "TLDE"
            keys.append((key, r, x, w, 1, main))
            x += w
    for key, r, col, w, h in NUMPAD:
        keys.append((key, r, NUMPAD_X + col, w, h, True))
    return keys


def key_widget(lib, keymap, key, level, main, held, w, h):
    text, kind = label(lib, keysym(lib, keymap, key, 0 if key in held else level))
    if kind == "empty":
        text = label(lib, keysym(lib, keymap, key, 0))[0]
    box = Gtk.Box()
    box.add_css_class("key")
    box.add_css_class("held" if key in held else "main" if main else "plain")
    box.add_css_class(kind)
    if key in HOMING:
        box.add_css_class("homing")
    if len(text) > 2:
        box.add_css_class("small")
    box.set_size_request(w, h)
    caption = Gtk.Label(label=text, hexpand=True, halign=Gtk.Align.CENTER)
    box.append(caption)
    return box


def build_layer(lib, keymap, layer):
    level, _, held = LAYERS[layer]
    board = Gtk.Fixed()
    for key, r, x, w, h, main in layout():
        x0 = round(x * UNIT)
        x1 = round((x + w) * UNIT) - GAP
        top = r * UNIT - (GAP + 1 if key == "RTRN2" else 0)
        bottom = (r + h) * UNIT - GAP
        widget = key_widget(lib, keymap, key, level, main, held, x1 - x0, bottom - top)
        if key in ("RTRN", "RTRN2"):
            widget.add_css_class("head" if key == "RTRN" else "tail")
        board.put(widget, x0, top)
    return board


def stylesheet():
    c = CONFIG["colors"]
    return f"""
window {{ background: transparent; }}
.panel {{
    background-color: {rgba(c['bg'], 0.72)};
    border-radius: 18px;
    padding: 10px 20px 20px 20px;
}}
stackswitcher {{ margin-bottom: 16px; }}
stackswitcher button {{
    background: none;
    border: none;
    box-shadow: none;
    border-radius: 0;
    padding: 8px 18px;
    color: {c['subtextDim']};
    font-family: "{c['font']}";
    font-weight: bold;
}}
stackswitcher button:hover {{ color: {c['text']}; }}
stackswitcher button:checked {{
    color: {c['accent']};
    box-shadow: inset 0 -2px {c['accent']};
}}
.key {{
    border-radius: 8px;
    border: 1px solid {rgba(c['textBright'], 0.06)};
    font-family: "{c['font']}";
    font-size: 17px;
}}
.main {{ background-color: {rgba(c['surfaceBright'], 0.7)}; color: {c['textBright']}; }}
.plain {{ background-color: {rgba(c['overlay'], 0.7)}; color: {c['subtext']}; }}
.held {{ background-color: {c['accent']}; color: {c['bg']}; border-color: {c['accentLight']}; }}
.main.control label {{ color: {c['accentLight']}; }}
.held label {{ color: {c['bg']}; }}
.head {{ border-bottom-right-radius: 0; }}
.tail {{ border-top-width: 0; border-top-left-radius: 0; border-top-right-radius: 0; }}
.small {{ font-size: 12px; }}
.empty label {{ opacity: 0.35; }}
.dead label {{ font-style: italic; color: {c['subtext']}; }}
.homing label {{ text-decoration-line: underline; text-decoration-color: {c['accent']}; }}
"""


class Popup(Gtk.Application):
    def __init__(self, layer):
        super().__init__(application_id=APP_ID, flags=Gio.ApplicationFlags.NON_UNIQUE)
        self.layer = layer

    def do_activate(self):
        lib, keymap = load_keymap()
        provider = Gtk.CssProvider()
        provider.load_from_string(stylesheet())
        Gtk.StyleContext.add_provider_for_display(
            Gdk.Display.get_default(), provider, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION
        )
        self.stack = Gtk.Stack(transition_type=Gtk.StackTransitionType.CROSSFADE)
        for n, (_, title, _) in LAYERS.items():
            self.stack.add_titled(build_layer(lib, keymap, n), str(n), f"{n} {title}")
        self.stack.set_visible_child_name(str(self.layer))
        switcher = Gtk.StackSwitcher(stack=self.stack, halign=Gtk.Align.CENTER)
        panel = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
        panel.add_css_class("panel")
        panel.append(switcher)
        panel.append(self.stack)
        window = Gtk.ApplicationWindow(application=self, title="kbd-layers", decorated=False, resizable=False)
        window.set_child(panel)
        keys = Gtk.EventControllerKey(propagation_phase=Gtk.PropagationPhase.CAPTURE)
        keys.connect("key-pressed", self.on_key)
        window.add_controller(keys)
        window.present()

    def on_key(self, _controller, keyval, _keycode, _state):
        name = Gdk.keyval_name(keyval)
        current = int(self.stack.get_visible_child_name())
        if name in ("Escape", "q"):
            self.quit()
        elif name in ("1", "2", "3", "4", "5", "6"):
            current = int(name)
        elif name in ("Right", "Tab", "l"):
            current = current % 6 + 1
        elif name in ("Left", "ISO_Left_Tab", "h"):
            current = (current - 2) % 6 + 1
        else:
            return False
        self.stack.set_visible_child_name(str(current))
        return True


def main():
    arg = sys.argv[1] if len(sys.argv) > 1 else "3"
    Popup(int(arg) if arg in ("1", "2", "3", "4", "5", "6") else 3).run([sys.argv[0]])


main()
