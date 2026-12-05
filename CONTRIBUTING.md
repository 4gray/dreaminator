# Contributing

Start with the [development guide](docs/development.md) and [roadmap](ROADMAP.md). Documentation is in English; the upcoming 0.12.2 interface has 15 language dictionaries. Keep browser language preferences separate from the shared TV language. Translation changes must preserve placeholders and be checked in both the web interface and the Python 2.7/3 plugin; dictionary coverage alone does not verify TV glyphs or text clipping.

For bugs, provide the receiver model, image/build, Python version, Dreaminator version, package filename and reproduction steps. State whether results come from real hardware, the simulator or the Python harness. Redact credentials and stream URLs. For security issues, follow [SECURITY.md](SECURITY.md).

Before submitting a change:

```sh
make test
make plugin-unit
make web-test         # browser behavior, language settings and responsive layouts
make icons ui-assets   # if artwork or its generator changed; commit the outputs
make ipk ipk-vuuno4kse
python3 tools/check_packages.py
```

Native plugin and playback changes also need `make sim` and `make plugin-test`. The simulator checks the MIPS executable; use the appropriate real receiver for hardware/player claims. Keep unrelated changes out of a PR, describe the resulting behavior and list tests actually run. Repository-owner pushes follow the local Codex/Greptile review policy; CI confirms the committed change.

The project is MIT licensed. Preserve third-party notices and the bundled Geist font license.
