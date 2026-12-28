"""Generate reminder SVG words with fontTools and system libharfbuzz.so.0."""
from ctypes import CDLL, POINTER, byref, c_char_p, c_int, c_void_p
from fontTools.ttLib import TTFont
from fontTools.pens.svgPathPen import SVGPathPen
import json
import re
h = CDLL('libharfbuzz.so.0')
P = c_void_p
I = c_int

def call(n, r, t, *args):
    f = getattr(h, 'hb_' + n)
    f.restype = r
    f.argtypes = t
    return f(*args)
from pathlib import Path
from fontTools.varLib.instancer import instantiateVariableFont
from io import BytesIO
root = Path(__file__).resolve().parents[1]
web = root / 'frontend'
f = instantiateVariableFont(TTFont(web / 'fonts/noto-naskh-arabic/NotoNaskhArabic.ttf'), {'wght': 500})
data = BytesIO()
f.save(data)
f = TTFont(BytesIO(data.getvalue()))
gs = f.getGlyphSet()
assert f['head'].unitsPerEm == 1000
blob = call('blob_create', P, [c_char_p, I, I, P, P], data.getvalue(), len(data.getvalue()), 0, None, None)
face = call('face_create', P, [P, I], blob, 0)
font = call('font_create', P, [P], face)

def word(s):
    b = call('buffer_create', P, [])
    call('buffer_add_utf8', None, [P, c_char_p, I, I, I], b, s.encode(), -1, 0, -1)
    call('buffer_guess_segment_properties', None, [P], b)
    call('shape', None, [P, P, P, I], font, b, None, 0)
    n = I()
    ids, pos = [call('buffer_get_glyph_' + k, POINTER(I), [P, P], b, byref(n)) for k in ('infos', 'positions')]
    x = 0
    paths = ''
    for i in range(0, n.value * 5, 5):
        assert ids[i]
        name = f.getGlyphName(ids[i])
        pen = SVGPathPen(gs)
        gs[name].draw(pen)
        dx = x + pos[i + 2]
        dy = pos[i + 3]
        paths += f'<path transform="translate({dx} {dy})" d="{pen.getCommands()}"/>'
        x += pos[i]
    call('buffer_destroy', None, [P], b)
    return f'<svg aria-hidden="true" width="{x / 1000}em" height="1.65em" viewBox="0 -1150 {x} 1650" fill="currentColor"><g transform="scale(1,-1)">{paths}</g></svg>'

words = set()
source = root / "backend/internal/masjidboard/display/reminder_content.go"
for line in source.read_text().splitlines():
    if line.strip().startswith('"'):
        fields = json.loads("[" + line.split("{", 1)[1].rsplit("}", 1)[0] + "]")
        words.update(fields[2].split())
# The post-Adhaan Dua shares the same shaped words as the reminders.
community = (web / "masjidboard-community-utils.js").read_text()
dua = re.search(r'const duaAfterAdhanArabic = "([^"]+)";', community)
words.update(dua.group(1).split())
assert words
outlines = {text: word(text) for text in sorted(words)}
(web / "masjidboard-reminder-outlines.js").write_text(
    "window.MasjidReminderOutlines=" + json.dumps(outlines, indent=2) + ";\n"
)
