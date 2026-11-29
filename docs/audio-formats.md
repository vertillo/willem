# Audio format checks

| Format | Indexing | Tag and cover writing |
| --- | --- | --- |
| MP3 | Yes | Round-trip verified |
| FLAC | Yes | Round-trip verified |
| M4A | Yes | Round-trip verified |
| RIFF/WAVE (.wav), including WAVE Extensible | Yes | Round-trip verified with embedded ID3v2 |
| RF64, BW64, Wave64 | Detected if supported by the reader | Read-only |
| Ogg Vorbis, Opus, AIFF | Detected if supported by the reader | Read-only |

Willem uses mtag v1.0.2. MP3 and WAV artist values use ID3 text frames, FLAC uses native Vorbis comments, and M4A uses the standard artist display field and an ARTISTS freeform field where needed for multiple values. The fixture tests cover native unknown FLAC values, Unicode, explicit clears and picture replacement.

WAV editing writes tags and cover to the embedded ID3v2 chunk. Existing RIFF INFO and other chunks keep their original bytes, including padding. If a file has RIFF INFO only, Willem carries its known values into ID3v2 during the first edit. Willem reads the ID3v2 values afterward, including intentional clears. Other players may show the original INFO values or omit the cover if they do not read ID3v2 in WAV.

Verification hashes the encoded payload. The MP3 check excludes leading ID3v2 and trailing ID3v1 metadata. FLAC excludes metadata blocks, M4A verifies each `mdat` payload and WAV verifies each `data` payload. Undo retains the raw container segments outside those payloads and reassembles them with the verified audio bytes. Corrupt RIFF files, unsupported WAV wrappers and WAV files with more than 64 MiB of non-audio bytes stay read-only. An edit that would exceed the RIFF size or undo limit fails before staging.
