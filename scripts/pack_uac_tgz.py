#!/usr/bin/env python3
"""Deterministically package files into a UAC-compatible .tar.gz archive."""
import gzip
import io
import sys
import tarfile


def main() -> int:
    if len(sys.argv) < 3:
        print("usage: pack_uac_tgz.py <output.tar.gz> <arcpath=srcpath> ...", file=sys.stderr)
        return 2

    out_path = sys.argv[1]
    mappings = []
    for arg in sys.argv[2:]:
        if "=" not in arg:
            print(f"invalid mapping {arg!r} (expected arcpath=srcpath)", file=sys.stderr)
            return 2
        arc, src = arg.split("=", 1)
        mappings.append((arc.lstrip("/"), src))

    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode="wb", mtime=0, compresslevel=9) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tf:
            for arc, src in sorted(mappings, key=lambda kv: kv[0]):
                with open(src, "rb") as fh:
                    data = fh.read()
                ti = tarfile.TarInfo(name=arc)
                ti.size = len(data)
                ti.mtime = 1700000000
                ti.mode = 0o644
                ti.uid = 0
                ti.gid = 0
                ti.uname = "root"
                ti.gname = "root"
                tf.addfile(ti, io.BytesIO(data))

    with open(out_path, "wb") as out_fh:
        out_fh.write(buf.getvalue())
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
