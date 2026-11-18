# Audio format checks

| Format | Indexing | Tag and cover writing |
| --- | --- | --- |
| MP3 | Yes | Round-trip verified |
| FLAC | Yes | Round-trip verified |
| M4A | Yes | Round-trip verified |
| WAV | Yes | Read-only |
| Ogg Vorbis, Opus, AIFF | Detected if supported by the reader | Read-only |

Willem uses mtag v1.0.2. MP3 artist values use ID3 text frames, FLAC uses native Vorbis comments, and M4A uses the standard artist display field and an ARTISTS freeform field where needed for multiple values. The fixture tests cover native unknown FLAC values, Unicode, explicit clears and picture replacement.

Verification hashes the encoded payload. The MP3 check excludes leading ID3v2 and trailing ID3v1 metadata, the FLAC check excludes metadata blocks, and the M4A check verifies each mdat payload. Undo retains the raw container segments outside those payloads and reassembles them with the verified audio bytes. The five opt-in source samples were opened read-only. Their edits and restores ran in temporary files.
