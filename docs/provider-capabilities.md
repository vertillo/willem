# Metadata provider checks

The opt-in live check exercised catalog search and release track lists with a public reference query. Credentials were loaded locally for the run.

| Provider | Search | Release track list | Artwork |
| --- | --- | --- | --- |
| MusicBrainz | Verified | Verified | Cover Art Archive reference generated for the release |
| Spotify Web API | Verified with Client Credentials | Verified | The release includes an artwork URL and requires attribution and a link to Spotify |
| Deezer | Verified without credentials | Verified without credentials | The release includes an artwork URL |
| Discogs | Verified with personal token | Verified | The release includes an artwork URL |

The live check verifies the response contains a reference to artwork. The artwork fetch, its permitted retention and embedding into files have separate checks. Provider content is displayed with source attribution. License or retention limits need review before enabling permanent reuse in tags or embedded artwork.

- [MusicBrainz API and rate limits](https://musicbrainz.org/doc/MusicBrainz_API)
- [Spotify Developer Policy](https://developer.spotify.com/policy)
- [Deezer developer terms](https://developers.deezer.com/termsofuse)
- [Discogs API Terms of Use](https://support.discogs.com/hc/en-us/articles/360009334593-API-Terms-of-Use)
