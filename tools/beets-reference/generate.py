"""Generate offline fixture data from the pinned upstream beets source."""
import datetime
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory

PIN = "00724b78377d06151ac6c672f3b2ba23b2688bfa"
YEAR = 2026

def generate():
    from importlib import import_module
    scoring = import_module("beets.autotag.distance")
    from beets.autotag.hooks import AlbumInfo, TrackInfo
    from beets.autotag.match import AlbumMatch, TrackMatch, _recommendation, assign_items
    from beets.library import Item
    from beets.util import Likelies
    from beets import metadata_plugins

    class FixtureDate(datetime.date):
        @classmethod
        def today(cls):
            return cls(YEAR, 11, 18)

    scoring.datetime.date = FixtureDate
    metadata_plugins.find_metadata_source_plugins = lambda: [object(), object()]
    metadata_plugins.get_penalty = lambda _: 0.5

    def components(distance):
        return {"value": distance.distance, "components": dict(distance.items())}

    def track(title, artist="", length=0, pos=0, medium=0, source=""):
        return {"title": title, "artist": artist, "durationMs": length * 1000,
                "trackPosition": pos, "releasePosition": pos, "discPosition": medium,
                "source": source}

    def item(row):
        return Item(title=row["title"] or "", artist=row["artist"], length=row["durationMs"] / 1000,
                    track=row["trackPosition"], disc=row["discPosition"], data_source=row["source"])

    def candidate(row):
        return TrackInfo(title=row["title"], artist=row["artist"], length=row["durationMs"] / 1000,
                         index=row["releasePosition"], medium_index=row["trackPosition"],
                         medium=row["discPosition"], data_source=row["source"])

    strings = [(None, None), (None, ""), ("Björk", "BJORK"), ("東京", "Dong Jing"),
               ("Artist feat. Guest", "Artist"), ("The Band", "Band, The"), ("You & Me", "you and me"),
               ("Track (Live)", "Track"), ("Song [Remix]", "Song"), ("a", "b"),
               ("Title (Single)", "Title"), ("L’amour", "L Amour")]
    fixture = {"commit": PIN, "year": YEAR, "strings": [
        {"a": a, "b": b, "expected": scoring.string_dist(a, b)} for a, b in strings
    ]}
    sets = [
        {"original":track("Refrain (Live)","Artist",200,3,1), "candidates":[
            track("Refrain", "Artist", 204, 3, 1), track("Refrain", "Different", 260, 6, 2),
            track("Refrain (Live)", "Artist", 200, 3, 1)]},
        {"original":track("Untitled","Various Artists",0), "candidates":[track("Different title","Artist",120)]},
        {"original":track("Truth","Artist",180,2,1,"MusicBrainz"),"candidates":[
            track("Truth","Artist",180,2,1,"Spotify"),track("Truth","Artist",180,2,1,"MusicBrainz")]},
        {"original":track("Track","Artist",200,1,1), "candidates":[track("Track", "Artist", 225,2,2),track("Track","Artist",200,1,1,"Discogs")]},
        {"original":track("Song","Artist",200), "candidates":[track("Very Different","Other",220),track("Unrelated","Someone",99)]},
        {"original":track("Nothing"),"candidates":[]},
    ]
    for case in sets:
        source = item(case["original"])
        rated = [scoring.track_distance(source, candidate(c), True) for c in case["candidates"]]
        order = sorted(range(len(rated)),key=lambda i: rated[i])
        case["expected"] = [components(d) for d in rated]
        case["order"] = order
        case["recommendation"] = _recommendation([
            TrackMatch(rated[i], candidate(case["candidates"][i]), source) for i in order
        ]).name
    fixture["rank"] = sets

    albums = [
        {"items":[track("Two","Artist",200,2),track("One","Artist",175,1)],
         "tracks":[track("One","Artist",175,1),track("Two","Artist",200,2),track("Three","Other",170,3)]},
        {"items":[track("One","Artist",175,1),track("Two","Artist",200,2),track("Bonus","Other",60,3)],
         "tracks":[track("One","Artist",175,1),track("Two","Artist",200,2)]},
        {"items":[track("Same","Other",180),track("Same","Other",180)],
         "tracks":[track("Same","Other",180),track("Same","Other",180)]},
    ]
    for case in albums:
        items = [item(row) for row in case["items"]]
        tracks = [candidate(row) for row in case["tracks"]]
        pairs, extra_items, extra_tracks = assign_items(items, tracks)
        original = Likelies({"artist":"Original Artist","album":"Album","media":None,"disctotal":1,
            "year":2000,"country":"GB","label":None,"catalognum":None,"albumdisambig":None,"mb_albumid":None,"data_source":None})
        album = AlbumInfo(tracks=tracks, artist="Various Artists", album="Album", va=True,
                          mediums=1, year=2001, original_year=1999, country="US")
        cost = scoring.distance(original,album,pairs,len(extra_items))
        index_of = lambda seq, value: next(i for i, x in enumerate(seq) if x is value)
        case.update(
            pairs=sorted([(index_of(items,a),index_of(tracks,b)) for a,b in pairs]),
            cost=sum(scoring.track_distance(a,b).distance for a,b in pairs),
            extraItems=len(extra_items), extraTracks=len(extra_tracks),
            album=components(cost),
            recommendation=_recommendation([AlbumMatch(cost, album, dict(pairs),extra_items,extra_tracks)]).name,
        )
    fixture["assignments"] = albums
    return fixture

if __name__ == "__main__":
    with TemporaryDirectory(prefix="willem-beets-config-") as root:
        os.environ["BEETSDIR"] = root
        target = Path(__file__).resolve().parents[2] / "internal/matching/testdata/beets.json"
        target.write_text(json.dumps(generate(), ensure_ascii=False, sort_keys=True, indent=2) + "\n")
