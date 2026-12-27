#!/usr/bin/env python3
"""Generate platform icon formats from the canonical UmaJPVPN PNG icon."""

import argparse
from pathlib import Path

from PIL import Image


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--ico", type=Path, required=True)
    args = parser.parse_args()

    with Image.open(args.source) as source:
        icon = source.convert("RGBA")
        icon.save(
            args.ico,
            format="ICO",
            sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)],
        )


if __name__ == "__main__":
    main()
