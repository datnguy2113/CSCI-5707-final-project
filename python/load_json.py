"""Optional transactional loader for an EMPTY PostgreSQL database with the project schema."""
import argparse
import json
from pathlib import Path
import psycopg
from psycopg import sql

TABLES = {
    'tournaments': ('tourid','name'),
    'teams': ('tid','name'),
    'divisions': ('divid','min_age','max_age'),
    'games': ('gameid','field','referee','divid','date','tourid','home_team_id','away_team_id'),
    'stats': ('gameid','tid','score'),
}

def load(folder, dsn):
    with psycopg.connect(dsn) as conn, conn.cursor() as cur:
        cur.execute(sql.SQL('LOCK TABLE {} IN ACCESS EXCLUSIVE MODE').format(sql.SQL(', ').join(map(sql.Identifier, TABLES))))
        for name in TABLES:
            cur.execute(sql.SQL('SELECT EXISTS (SELECT 1 FROM {})').format(sql.Identifier(name)))
            if cur.fetchone()[0]:
                raise RuntimeError(f'{name} is not empty; refusing to overwrite data')
        for name, cols in TABLES.items():
            rows=json.loads((folder/f'{name}.json').read_text())
            statement=sql.SQL('INSERT INTO {} ({}) {} VALUES ({})').format(sql.Identifier(name),sql.SQL(', ').join(map(sql.Identifier,cols)),sql.SQL('OVERRIDING SYSTEM VALUE' if name!='stats' else ''),sql.SQL(', ').join(sql.Placeholder() for _ in cols))
            cur.executemany(statement,[tuple(row[c] for c in cols) for row in rows])
            if name!='stats' and rows:
                cur.execute('SELECT setval(pg_get_serial_sequence(%s, %s), %s, true)',(name,cols[0],max(row[cols[0]] for row in rows)))
            print(f'{name}: {len(rows)}')
    print('Import committed.')

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('folder',type=Path);p.add_argument('--dsn',required=True);a=p.parse_args();load(a.folder,a.dsn)
