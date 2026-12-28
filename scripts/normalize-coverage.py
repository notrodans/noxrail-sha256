"""Map module-relative Cobertura paths to repository paths without dropping data."""

import sys
import xml.etree.ElementTree as ET
from pathlib import Path


root = Path.cwd().resolve()
module = (root / sys.argv[1]).resolve()
tree = ET.parse(sys.stdin)
classes = tree.findall('.//class')
if not classes:
    raise SystemExit('Coverage conversion emitted no source classes')
for cls in classes:
    source = (module / cls.attrib['filename']).resolve()
    if not source.is_file() or not source.is_relative_to(module):
        raise SystemExit(f'Coverage source outside module or missing: {source}')
    cls.set('filename', source.relative_to(root).as_posix())
for source in tree.findall('.//source'):
    source.text = '.'
tree.write(sys.stdout.buffer, encoding='utf-8', xml_declaration=True)
