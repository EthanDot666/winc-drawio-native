"""Portable protocol-test helpers. Pillow is optional; CI needs only Python."""
import os, pathlib, struct, zlib
def native_path(root):
    return str(pathlib.Path(os.environ["NATIVE_DIAGRAMS_EXE"])) if "NATIVE_DIAGRAMS_EXE" in os.environ else str(root/"bin"/("drawio-native.exe" if os.name=="nt" else "drawio-native"))
def rss(pid):
    try:
        return next((x.strip() for x in pathlib.Path(f"/proc/{pid}/status").read_text().splitlines() if x.startswith("VmRSS:")),"unavailable")
    except OSError:
        return "unavailable on this platform"
try:
    from PIL import Image
except ImportError:
    class AlphaChannel:
        def __init__(self,data): self.data=data
        def getextrema(self): return min(self.data),max(self.data)
    class Image:
        def __init__(self,size,data):
            self.size=size;self.data=data
            assert len(data)==size[0]*size[1]*4
        @classmethod
        def frombytes(cls,mode,size,data):
            assert mode=="RGBA"
            return cls(size,data)
        def getchannel(self,name):
            assert name=="A"
            return AlphaChannel(self.data[3::4])
        def tobytes(self):
            return self.data
        def getpixel(self,xy):
            x,y=xy;w,h=self.size
            assert 0<=x<w and 0<=y<h
            i=(y*w+x)*4
            return tuple(self.data[i:i+4])
        def crop(self,box):
            left,top,right,bottom=box;w,h=self.size
            assert 0<=left<=right<=w and 0<=top<=bottom<=h
            data=b"".join(self.data[(y*w+left)*4:(y*w+right)*4] for y in range(top,bottom))
            return Image((right-left,bottom-top),data)
        def save(self,path):
            w,h=self.size
            def chunk(kind,data):
                return struct.pack(">I",len(data))+kind+data+struct.pack(">I",zlib.crc32(kind+data)&0xffffffff)
            pixels=b"".join(b"\0"+self.data[i*w*4:(i+1)*w*4] for i in range(h))
            path=pathlib.Path(path);path.parent.mkdir(parents=True,exist_ok=True)
            path.write_bytes(b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",w,h,8,6,0,0,0))+chunk(b"IDAT",zlib.compress(pixels,6))+chunk(b"IEND",b""))
