# CSCI 5707 — My7on7 spreadsheet-to-JSON ETL

Source: the eight Excel workbooks in the supplied `CSCI 5707 project - Sport Data` Drive folder.
Target: `backend/src/migrations/table.sql` in `datnguy2113/CSCI-5707-final-project`, main branch as reviewed December 8, 2026.

## Deliverables

`output/tournaments.json`, `teams.json`, `divisions.json`, `games.json`, `stats.json` each contains an array of objects with the exact SQL column names. `output/validation_report.json` describes counts, data decisions, division labels and field codes. `output/game_provenance.json` maps each generated game ID to source workbook, sheet, row, original team labels, time and field. The last two files are metadata, not SQL tables.

## Run the converter

Python 3.10+; copy `main.py` and `requirements.txt` to the project's `python/` directory. Place the eight original workbooks in a local private `raw_data/` folder (do not commit source spreadsheets). From `python/`:

```sh
python -m pip install -r requirements.txt
python main.py raw_data output
```

The supplied output is already generated. The default conversion excludes referee names for a shareable dataset. If you have permission to use the names in a private database, rerun with `--include-referees` to preserve Shakopee's Ref #1 where known. Other tournament exports do not contain referee names.

## Database integration

These JSON files are a **replacement seed for an empty database**, not an append to the current hardcoded SQL inserts. IDs are assigned sequentially, retaining the existing Shakopee team order and game sequence. The current migration drops the tables and inserts Shakopee on every backend startup. Dat should separate the CREATE TABLE definitions from the DROP/INSERT statements and stop recreating the database on startup before loading the JSON. Use a fresh development database. Do not run a destructive migration against real data.

An optional loader is included. Run the CREATE TABLE statements only in a fresh PostgreSQL database, then:

```sh
python -m pip install 'psycopg[binary]>=3.1,<4'
python load_json.py output --dsn "$DATABASE_URL"
```

The loader refuses to import into nonempty target tables, inserts parent tables before Games and Stats, uses `OVERRIDING SYSTEM VALUE` for identity IDs, and advances identity sequences. It is provided for integration; a live PostgreSQL server was not available for execution testing.

## Data-quality decisions

- 594 completed-game source rows become 588 unique games. Six crossover games in Great Lakes are repeated in two division sections. The six duplicated field labels disagree, so the corresponding field values are null. Both source rows are retained in provenance.
- Shakopee uses the scored primary sheet, not the overlapping alternative schedules. Its final-day shorthand team names are reconciled to the existing SQL seed; the October 3 date is carried through blank and `Champ` date cells.
- Younger and older Ultimate Warfare sessions are distinct tournament records because the event dates differ. Four bracket-winner placeholders in two championship games were resolved using their preceding semifinal scores.
- Team identity for 7on7 events uses case-insensitive exact names plus division. Color variants remain separate. Uncertain aliases (e.g. Hitmen vs. MN Hitmen) are not merged. The same team name and division across events is treated as the same team for this project, not a verified roster identity.
- Age group labels are represented by separate division IDs; for U groups, max_age is the numeric label and min_age is unknown. Varsity ages are unknown. The current schema cannot store a division name or gender explicitly; consult the validation report for the label mapping. Shakopee age ranges follow existing SQL.
- Numeric field numbers are retained; lettered subfields are encoded as distinct integers (e.g. 7A=171, 7B=172). Consult the report for mappings. Missing/conflicting fields remain null. Source time and field labels are in provenance because the SQL schema does not support them directly.
- The source tournament exports do not identify home/away: first-listed team is assigned home and second-listed away as a consistent convention.
- No player records, personal contact details, referee names or raw workbooks are included in this default package. Confirm permission to publish team names and results before committing to the public repository.

## Validation

The converter checks uniqueness of all generated primary keys, all foreign key references, nonnegative integer scores, distinct opposing teams, and exactly two score records for each game matching the participating teams. All checks passed for the included output. No PostgreSQL server integration test was performed.
