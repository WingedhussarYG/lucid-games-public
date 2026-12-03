"""Replace the icon family in the pinned unsigned Electron runtime during ZIP streaming."""
import struct


def brand_executable(source, target, icon):
    # Preserve all linker, code, and non-icon resources. The lock file pins the PE layout.
    header = source.read(65536)
    pe, = struct.unpack_from('<I', header, 0x3c)
    if header[pe:pe+4] != b'PE\0\0':
        raise ValueError('Invalid Electron executable')
    sections, = struct.unpack_from('<H', header, pe+6)
    optional_size, = struct.unpack_from('<H', header, pe+20)
    optional = pe+24
    if struct.unpack_from('<H', header, optional)[0] != 0x20b:
        raise ValueError('Expected PE32+ runtime')
    if any(struct.unpack_from('<II', header, optional+112+4*8)):
        raise ValueError('Package the branded application before publisher signing')
    for i in range(sections):
        section = optional+optional_size+i*40
        if header[section:section+8].rstrip(b'\0') == b'.rsrc':
            _,base,size,offset = struct.unpack_from('<IIII', header, section+8)
            break
    else:
        raise ValueError('Missing icon resources')
    if offset < len(header):
        raise ValueError('Unexpected position of PE resources')
    target.write(header)
    remaining = offset-len(header)
    while remaining:
        chunk = source.read(min(remaining, 1024*1024))
        if not chunk:
            raise ValueError('Truncated runtime')
        target.write(chunk)
        remaining -= len(chunk)
    resources = bytearray(source.read(size))
    if len(resources) != size:
        raise ValueError('Truncated resource section')

    def children(at):
        named,numbered = struct.unpack_from('<HH', resources, at+12)
        if at+16+8*(named+numbered) > len(resources):
            raise ValueError('Invalid PE resource index')
        return [struct.unpack_from('<II',resources,at+16+i*8) for i in range(named+numbered)]

    blobs = {}
    for kind, branch in children(0):
        if kind not in (3,14):
            continue
        for resource_id, languages in children(branch & 0x7fffffff):
            for language, entry in children(languages & 0x7fffffff):
                rva,capacity = struct.unpack_from('<II',resources,entry)
                start = rva-base
                if start < 0 or start+capacity > size:
                    raise ValueError('Invalid PE icon offset')
                blobs[kind,resource_id,language] = entry,start,capacity

    ico = icon.read_bytes()
    zero,kind,count = struct.unpack_from('<HHH',ico)
    if (zero,kind) != (0,1):
        raise ValueError('Expected ICO file')
    images = {}
    for i in range(count):
        w,h,colours,reserved,planes,bits,length,data = struct.unpack_from('<BBBBHHII',ico,6+i*16)
        if w == h and data+length <= len(ico):
            images[w or 256] = ((w,h,colours,reserved,planes or 1,bits,length),ico[data:data+length])
    for (kind,_,language), (_,group,group_size) in blobs.items():
        if kind != 14:
            continue
        count, = struct.unpack_from('<H',resources,group+4)
        if group_size != 6+14*count:
            raise ValueError('Unexpected icon family layout')
        for i in range(count):
            entry = group+6+14*i
            desired = resources[entry] or 256
            icon_id, = struct.unpack_from('<H',resources,entry+12)
            index,start,capacity = blobs[3,icon_id,language]
            choices = [w for w,(_,raw) in images.items() if w <= desired and len(raw) <= capacity]
            if not choices:
                raise ValueError('The launcher icon does not fit the Electron resource')
            metadata,raw = images[max(choices)]
            struct.pack_into('<BBBBHHIH',resources,entry,*metadata,icon_id)
            struct.pack_into('<I',resources,index+4,len(raw))
            resources[start:start+len(raw)] = raw
            resources[start+len(raw):start+capacity] = bytes(capacity-len(raw))
    target.write(resources)
    while chunk := source.read(1024*1024):
        target.write(chunk)
