# Third-party notices

The metadata distance and recommendation rules are adapted from [beets v2.14.1](https://github.com/beetbox/beets/tree/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag). Beets is MIT-licensed, copyright (c) 2010–2016 Adrian Sampson. Its [license text](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/LICENSE) is retained in [licenses/beets-MIT.txt](licenses/beets-MIT.txt).

Album assignment uses [go-lap v0.1.0](https://github.com/PloyBox/go-lap/tree/v0.1.0), licensed under Apache-2.0. Its solver derives from gatagat/lap under BSD-2-Clause. The original notices accompany the solver's [NOTICE](https://github.com/PloyBox/go-lap/blob/v0.1.0/NOTICE).

The parity fixtures use an isolated beets v2.14.1 configuration, a fixed evaluation year, and a provider mismatch penalty of 0.5 with multiple sources. The Python environment is for fixture generation.

The release image includes the notices for compiled Go dependencies and frontend runtime dependencies under `/usr/share/licenses/willem/`. Versions are pinned in [go.mod](../go.mod), [package-lock.json](../prototype/package-lock.json) and the [Dockerfile](../Dockerfile). Chromaprint runs as the separate `fpcalc` executable from [Alpine's package](https://pkgs.alpinelinux.org/package/v3.22/community/x86_64/chromaprint), with [upstream license information](https://github.com/acoustid/chromaprint/tree/v1.5.1).
