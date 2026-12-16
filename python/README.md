# CSCI 5707 — My7on7 spreadsheet-to-JSON ETL

Source: the eight Excel workbooks in the supplied `CSCI 5707 project - Sport Data` Drive folder.
Target: `backend/src/migrations/table.sql` in `datnguy2113/CSCI-5707-final-project`, main branch as reviewed December 16, 2026 (SQL blob 052765c4e516c64ebc89a477efe67b6f0d758577).

## Deliverables

`output/tournaments.json`, `teams.json`, `divisions.json`, `games.json`, `stats.json` and the new `registers.json` each contains an array of objects with the exact SQL column names. `output/validation_report.json` describes counts, data decisions, division labels and field codes. `output/game_provenance.json` maps each generated game ID to source workbook, sheet, row, original team labels, time and field. The last two files are metadata, not SQL tables.

The new `Registers(tid, tourid)` table contains 238 unique team/tournament pairs from game appearances and standings, plus the Shakopee roster. It uses the composite primary key in Dat's updated schema; teams that participate repeatedly within one event have only one registration row.

| Table | Rows |
|---|---:|
| Tournaments | 8 |
| Teams | 173 |
| Divisions | 15 |
| Registers | 238 |
| Games | 588 |
| Stats | 1,176 |

## Run the converter

Python 3.10+; copy `main.py`, `validate_json.py`, and `requirements.txt` to the project's `python/` directory. Place the eight original workbooks in a local private `raw_data/` folder (do not commit source spreadsheets). From `python/`:

```sh
python -m pip install -r requirements.txt
python main.py raw_data output
python validate_json.py output
```

The supplied output is already generated. The default conversion excludes referee names for a shareable dataset. If you have permission to use the names in a private database, rerun with `--include-referees` to preserve Shakopee's Ref #1 where known. Other tournament exports do not contain referee names.

## Database integration

These JSON files are a **replacement seed for an empty database**, not an append to the current hardcoded SQL inserts. IDs are assigned sequentially, retaining the existing Shakopee team order and game sequence. The current migration drops the tables and inserts Shakopee on every backend startup. Dat should separate the CREATE TABLE definitions from the DROP/INSERT statements and stop recreating the database on startup before loading the JSON. Use a fresh development database. Do not run a destructive migration against real data.

An optional loader is included. The included `schema_only.sql` contains the latest six CREATE TABLE statements without any DROP TABLE or INSERT commands. Create a fresh development database and set DATABASE_URL to its connection string, then:

```sh
python -m pip install 'psycopg[binary]>=3.1,<4'
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f schema_only.sql
python load_json.py output --dsn "$DATABASE_URL"
```

The loader validates all six JSON tables, refuses to import into nonempty target tables, inserts Tournaments, Teams and Divisions before Registers, Games and Stats, uses `OVERRIDING SYSTEM VALUE` only for identity tables, and advances their identity sequences. Registers has no generated identity; its two foreign keys are inserted as provided. It is provided for integration; a live PostgreSQL server was not available for execution testing.

## Data-quality decisions

- 594 completed-game source rows become 588 unique games. Six crossover games in Great Lakes are repeated in two division sections. The six duplicated field labels disagree, so the corresponding field values are null. Both source rows are retained in provenance.
- Shakopee uses the scored primary sheet, not the overlapping alternative schedules. Its final-day shorthand team names are reconciled to the existing SQL seed; the October 3 date is carried through blank and `Champ` date cells.
- Younger and older Ultimate Warfare sessions are distinct tournament records because the event dates differ. Four bracket-winner placeholders in two championship games were resolved using their preceding semifinal scores.
- Team identity for 7on7 events uses case-insensitive exact names plus division. All 154 converter-added division suffixes were removed from the display names while keeping the original 173 IDs. For example, SF Sharks in 8U and 15U have the same name but different IDs. Source-embedded identifiers (e.g. Grind 8U White vs. Grind 10U White) and the existing Shakopee seed names are retained to avoid conflating actual names. Color variants remain separate. Join and group by tid rather than name; the validation report maps each team ID to its original division label. Uncertain aliases (e.g. Hitmen vs. MN Hitmen) are not merged. The same team name and division across events is treated as the same team for this project, not a verified roster identity.
- Age group labels are represented by separate division IDs; for U groups, max_age is the numeric label and min_age is unknown. Varsity ages are unknown. The current schema cannot store a division name or gender explicitly; consult the validation report for the label mapping. Shakopee age ranges follow existing SQL.
- Numeric field numbers are retained; lettered subfields are encoded as distinct integers (e.g. 7A=171, 7B=172). Consult the report for mappings. Missing/conflicting fields remain null. Source time and field labels are in provenance because the SQL schema does not support them directly.
- The source tournament exports do not identify home/away: first-listed team is assigned home and second-listed away as a consistent convention.
- No player records, personal contact details, referee names or raw workbooks are included in this default package. Confirm permission to publish team names and results before committing to the public repository.

## Validation

The converter and standalone validator check exact SQL column names, uniqueness of primary keys (including the composite registration key), foreign key references, registration of every participant in its tournament, nonnegative integer scores, distinct opposing teams, and exactly two scores per game matching the participating teams. All checks passed after rerunning the eight original Excel workbooks. Game data, score data, provenance, tournament IDs, division IDs, and team IDs are unchanged from the previous output. No live PostgreSQL server integration test was performed. The backend must not execute its current destructive migration on startup if it is to keep the imported seed.
