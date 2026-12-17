"""Validate the seven-table My7on7 JSON seed before importing it."""
import argparse
import collections
import datetime
import json
from pathlib import Path

TABLES = {
    'tournaments': ('tourid', 'name'),
    'teams': ('tid', 'name', 'is_boy'),
    'divisions': ('divid', 'min_age', 'max_age'),
    'dates': ('dateid', 'day', 'month', 'year'),
    'registers': ('tid', 'tourid'),
    'games': ('gameid', 'field', 'referee', 'divid', 'dateid', 'tourid', 'home_team_id', 'away_team_id'),
    'stats': ('gameid', 'tid', 'score'),
}
IDENTITY_TABLES = {'tournaments', 'teams', 'divisions', 'dates', 'games'}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def validate(tables):
    """Check schema shapes, keys, game scores and participation integrity."""
    for name, cols in TABLES.items():
        rows = tables[name]
        require(isinstance(rows, list), f'{name} must be a JSON array')
        for row in rows:
            require(isinstance(row, dict) and set(row) == set(cols),
                    f'{name}: unexpected columns {row!r}')

    ids = {}
    for name in IDENTITY_TABLES:
        key = TABLES[name][0]
        values = [row[key] for row in tables[name]]
        require(all(type(value) is int and value > 0 for value in values),
                f'{name}: invalid identity ID')
        ids[name] = set(values)
        require(len(values) == len(ids[name]), f'{name}: duplicate identity ID')

    for name in ('tournaments', 'teams'):
        for row in tables[name]:
            require(isinstance(row['name'], str) and row['name'].strip(),
                    f'{name}: invalid name')

    for row in tables['teams']:
        require(type(row['is_boy']) is bool, f"Teams: boolean is_boy required for team {row['tid']}")

    calendar = set()
    for row in tables['dates']:
        parts = (row['year'], row['month'], row['day'])
        require(all(type(value) is int for value in parts), f'Dates: non-integer calendar date {row}')
        value = datetime.date(*parts)  # Reject invalid months, days and leap dates.
        require(value not in calendar, f'Dates: duplicate calendar date {row}')
        calendar.add(value)

    registrations = set()
    for row in tables['registers']:
        pair = row['tid'], row['tourid']
        require(type(pair[0]) is int and type(pair[1]) is int
                and pair[0] in ids['teams'] and pair[1] in ids['tournaments'],
                f'Registers: invalid foreign key {pair}')
        require(pair not in registrations, f'Registers: duplicate primary key {pair}')
        registrations.add(pair)

    for row in tables['divisions']:
        low, high = row['min_age'], row['max_age']
        require(all(v is None or (type(v) is int and v >= 0) for v in (low, high)),
                f'Divisions: invalid ages {row}')
        require(low is None or high is None or low <= high, f'Divisions: reversed age range {row}')

    scores = collections.defaultdict(set)
    for row in tables['stats']:
        gid, tid, score = row['gameid'], row['tid'], row['score']
        require(type(gid) is int and gid in ids['games']
                and type(tid) is int and tid in ids['teams'], f'Stats: invalid foreign key {row}')
        require(type(score) is int and score >= 0, f'Stats: invalid score {row}')
        require(tid not in scores[gid], f'Stats: duplicate game/team score {row}')
        scores[gid].add(tid)

    for g in tables['games']:
        gid, did, dateid, event, home, away = (g[k] for k in
            ('gameid', 'divid', 'dateid', 'tourid', 'home_team_id', 'away_team_id'))
        require(all(type(v) is int for v in (did, dateid, event, home, away)) and
                did in ids['divisions'] and dateid in ids['dates'] and event in ids['tournaments'] and
                home in ids['teams'] and away in ids['teams'], f'Games: invalid foreign key {gid}')
        require(home != away, f'Games: self-match {gid}')
        require((home, event) in registrations and (away, event) in registrations,
                f'Games: unregistered participant {gid}')
        require(scores[gid] == {home, away}, f'Games: missing or mismatched score {gid}')
        require(g['field'] is None or (type(g['field']) is int and g['field'] >= 0),
                f'Games: invalid field {gid}')
        require(g['referee'] is None or isinstance(g['referee'], str),
                f'Games: invalid referee {gid}')

    return {name: len(tables[name]) for name in TABLES}


def read_tables(folder):
    return {name: json.loads((folder / f'{name}.json').read_text(encoding='utf-8'))
            for name in TABLES}


if __name__ == '__main__':
    p = argparse.ArgumentParser()
    p.add_argument('folder', type=Path)
    args = p.parse_args()
    print(json.dumps(validate(read_tables(args.folder)), indent=2))
    print('PASS: schema, primary keys, foreign keys, registrations, calendar dates, team categories and scores')
