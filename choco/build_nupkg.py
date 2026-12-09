#!/usr/bin/env python3
"""Build the .nupkg without choco (e.g. on Linux): the same layout `choco pack` writes.
   python3 build_nupkg.py <path to coldplunge-calc.exe> <output dir>
Zip with the .nuspec at the root, tools/, and the OPC parts NuGet expects
([Content_Types].xml, _rels/.rels, package/services/metadata/core-properties/*.psmdcp)."""
import hashlib, os, sys, uuid, zipfile
import xml.etree.ElementTree as ET
from xml.sax.saxutils import escape

here = os.path.dirname(os.path.abspath(__file__))
exe, outdir = sys.argv[1], sys.argv[2]
ns = {'n': 'http://schemas.microsoft.com/packaging/2015/06/nuspec.xsd'}
spec_path = os.path.join(here, 'coldplunge-calc.nuspec')
meta = ET.parse(spec_path).getroot().find('n:metadata', ns)
get = lambda k: (meta.find('n:' + k, ns).text or '').strip()
pid, ver = get('id'), get('version')

files = [('tools/coldplunge-calc.exe', open(exe, 'rb').read())]
for name in ('LICENSE.txt', 'VERIFICATION.txt'):
    files.append(('tools/' + name, open(os.path.join(here, 'tools', name), 'rb').read()))

# The checksum in VERIFICATION.txt must be the one of the embedded exe.
sha = hashlib.sha256(files[0][1]).hexdigest().upper()
assert sha in files[2][1].decode(), 'VERIFICATION.txt checksum does not match ' + exe

# The nuspec inside the package has no <files> element (as choco pack writes it).
spec = open(spec_path, encoding='utf-8').read()
start, end = spec.find('  <files>'), spec.find('</files>')
if start >= 0:
    spec = spec[:start] + spec[end + len('</files>\n'):]

rid = lambda: 'R' + uuid.uuid4().hex[:16].upper()
core = 'package/services/metadata/core-properties/%s.psmdcp' % uuid.uuid4().hex
rels = ('<?xml version="1.0" encoding="utf-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
        '<Relationship Type="http://schemas.microsoft.com/packaging/2010/07/manifest" Target="/%s.nuspec" Id="%s" />'
        '<Relationship Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="/%s" Id="%s" />'
        '</Relationships>') % (pid, rid(), core, rid())
types = ('<?xml version="1.0" encoding="utf-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
         '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml" />'
         '<Default Extension="nuspec" ContentType="application/octet" />'
         '<Default Extension="exe" ContentType="application/octet" />'
         '<Default Extension="txt" ContentType="application/octet" />'
         '<Default Extension="psmdcp" ContentType="application/vnd.openxmlformats-package.core-properties+xml" />'
         '</Types>')
props = ('<?xml version="1.0" encoding="utf-8"?><coreProperties xmlns:dc="http://purl.org/dc/elements/1.1/" '
         'xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" '
         'xmlns="http://schemas.openxmlformats.org/package/2006/metadata/core-properties">'
         '<dc:creator>%s</dc:creator><dc:description>%s</dc:description><dc:identifier>%s</dc:identifier>'
         '<version>%s</version><keywords>%s</keywords><dc:title>%s</dc:title><lastModifiedBy>build_nupkg.py</lastModifiedBy>'
         '</coreProperties>') % tuple(escape(x) for x in (get('authors'), get('description'), pid, ver, get('tags'), get('title')))

os.makedirs(outdir, exist_ok=True)
out = os.path.join(outdir, '%s.%s.nupkg' % (pid, ver))
with zipfile.ZipFile(out, 'w', zipfile.ZIP_DEFLATED) as z:
    z.writestr('_rels/.rels', rels)
    z.writestr(pid + '.nuspec', spec)
    for name, data in files:
        z.writestr(name, data)
    z.writestr(core, props)
    z.writestr('[Content_Types].xml', types)
print(out, os.path.getsize(out), 'bytes, exe sha256', sha)
