"""Entry point: `python3 -m spip.check INSTANCE.json OUTPUT.json`."""

from .checker import main

if __name__ == "__main__":
    raise SystemExit(main())
