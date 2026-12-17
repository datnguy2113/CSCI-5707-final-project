# CSCI 5707 — My7on7 spreadsheet-to-JSON ETL (final schema)

Source: eight Excel workbooks in the supplied CSCI 5707 project - Sport Data Google Drive folder.
Target: `backend/src/migrations/table.sql` on the main branch of `datnguy2113/CSCI-5707-final-project`, reviewed December 17, 2026 (SQL blob `98f05cb2cbcd839377f236498edffdad8c64bc46`).

## Final schema changes

- Teams: add `is_boy` (JSON boolean). Explicitly girls divisions map to false; the ordinary/unlabeled age or grade divisions map to true (boys/open), matching Dat's Shakopee seed. This is a competition category, not personal gender verification.
- Dates: add `dates.json` with `dateid`, `day`, `month`, `year`. One unique ID per calendar date across all tournaments. Shakopee keeps date IDs 1–4 matching Dat's SQL seed.
- Games: replace ISO `date` string with `dateid` foreign key. All original game IDs, dates, participants and scores remain unchanged.
- Registers: keep one unique pair `(tid, tourid)` per participating team and tournament.
- Team identities continue to use exact normalized names plus source division. Team display names match the existing GitHub records, including the two manual Grind name corrections.

## Output

| JSON table | Rows |
|---|---:|
| tournaments.json | 8 |
| teams.json | 173 |
| divisions.json | 15 |
| dates.json | 16 |
| registers.json | 238 |
| games.json | 588 |
| stats.json | 1,176 |
| **Total** | **2,214** |

`output/validation_report.json` and `output/game_provenance.json` are documentation, not database tables. The validation report records categories, counts, source division labels, registration coverage, and field codes. The provenance file links each game to workbook/source rows.

## Events with both categories

| Tournament | Boys/open registrations | Girls registrations | Boys/open games | Girls games |
|---|---:|---:|---:|---:|
| Shakopee Flag Football | 13 | 6 | 59 | 22 |
| Battle of the North | 57 | 6 | 135 | 10 |
| MidAmerican Madness | 41 | 6 | 96 | 10 |
| Midwest Legends | 59 | 4 | 143 | 9 |

All eight available tournaments are retained, rather than discarding the four with no explicitly girls divisions. There are 155 boys/open and 18 girls team IDs overall. Counts are per tournament registration, so recurring teams may count in multiple events. The four mixed-category tournaments provide 192 registrations and 484 completed games. `category_analysis.sql` contains optional reporting queries using the new schema. Only Shakopee uses its schedule-export layout among the eight supplied workbooks; the other seven use standings/results exports.

## Run the converter

Use Python 3.10+. Extract or copy this package into the project's `python/` folder. Keep the eight original workbooks in a local private `raw_data/` folder (do not commit raw spreadsheets). From the `python/` directory:

```sh
python -m pip install -r requirements.txt
python main.py raw_data output
python validate_json.py output
```

The output is already generated from all eight source spreadsheets. The default excludes referee names. Only use the optional `--include-referees` flag for a permitted private dataset.

## Database integration

This package is a **complete replacement seed for an empty development database**, not an append to the existing SQL inserts. The existing backend migration drops tables and seeds Shakopee on startup; the team must disable that destructive startup migration to keep imported data.

The included `schema_only.sql` is the seven CREATE TABLE statements copied from the final schema, without DROP TABLE or INSERT statements. Create a new PostgreSQL development database, set `DATABASE_URL` to its connection string and run:

```sh
python -m pip install 'psycopg[binary]>=3.1,<4'
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f schema_only.sql
python load_json.py output --dsn "$DATABASE_URL"
```

The loader validates all seven tables and refuses to import into nonempty target tables. It loads identity parents (including Dates) first, then Registers, Games and Stats. It preserves provided IDs using PostgreSQL's OVERRIDING SYSTEM VALUE only on identity tables, and advances their sequences. The new dateid column is loaded as an integer identity reference. No live PostgreSQL server was available for testing; an adapted SQLite schema test exercises relational constraints, and Python validation verifies the original PostgreSQL column names.

## Data decisions and limitations

- 594 completed source rows become 588 games. Six repeated Great Lakes crossover games are deduplicated; conflicting field numbers become null. Both source rows remain in provenance.
- Shakopee uses the scored primary sheet, not the overlapping alternative schedules. October short team names are reconciled to the SQL seed; October 3 carries through blank/Champ cells.
- Ultimate Warfare younger and older sessions have different event dates and remain separate tournaments; four bracket placeholders are resolved from preceding semifinal scores.
- Source division labels, not names, determine the competition category. The unlabeled divisions are treated as boys/open, not verified boys-only rosters. The database preserves separate team IDs for the same name competing in different divisions. Use tid to join/group, not name.
- U categories use the numeric label as max_age, unknown min_age; Varsity ages are unknown. Division names are preserved in the report because the final schema lacks division-name columns. Shakopee age ranges follow the SQL seed.
- Numeric fields are retained; lettered field identifiers receive distinct integer codes, and missing/conflicting data remains null.
- Source first/second team order is used as home/away consistently; the event exports do not explicitly designate home/away.
- No raw spreadsheet, contact, player data, or referee names are included by default. Confirm permission to publish derived event results before committing to the public repository.
