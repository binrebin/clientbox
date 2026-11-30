"""Contact sheet of PNG frames: python3 src/sheet.py out.png a.png b.png ..."""
import sys
from PIL import Image
files = sys.argv[2:]
rows = (len(files) + 1) // 2
s = Image.new('RGB', (1920, rows * 540), 'red')
for i, f in enumerate(files):
    s.paste(Image.open(f).convert('RGB').resize((956, 538), Image.LANCZOS), ((i % 2) * 964, (i // 2) * 542 if False else (i // 2) * 540))
s.save(sys.argv[1])
