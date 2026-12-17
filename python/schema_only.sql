-- DDL only from backend/src/migrations/table.sql (Git blob 98f05cb2cbcd839377f236498edffdad8c64bc46).
-- Run in a fresh development database. No destructive statements or seed inserts.
CREATE TABLE IF NOT EXISTS Tournaments (
    tourid BIGINT GENERATED ALWAYS AS IDENTITY,
    name TEXT,
    PRIMARY KEY (tourid)
);

CREATE TABLE IF NOT EXISTS Teams (
    tid BIGINT GENERATED ALWAYS AS IDENTITY,
    name TEXT,
    is_boy BOOLEAN,
    PRIMARY KEY (tid)
);

CREATE TABLE IF NOT EXISTS Divisions (
    divid BIGINT GENERATED ALWAYS AS IDENTITY,
    min_age int,
    max_age int,
    PRIMARY KEY (divid)
);

CREATE TABLE IF NOT EXISTS Dates (
    dateid BIGINT GENERATED ALWAYS AS IDENTITY,
    day int,
    month int,
    year int,
    PRIMARY KEY (dateid),
    UNIQUE (year, month, day)
);

CREATE TABLE IF NOT EXISTS Games (
    gameid BIGINT GENERATED ALWAYS AS IDENTITY,
    field int,
    referee TEXT,
    divid BIGINT NOT NULL,
    dateid BIGINT,
    tourid BIGINT NOT NULL,
    home_team_id BIGINT,
    away_team_id BIGINT,
    PRIMARY KEY (gameid),
    FOREIGN KEY (divid) REFERENCES Divisions ON DELETE NO ACTION,
    FOREIGN KEY (tourid) REFERENCES Tournaments ON DELETE NO ACTION,
    FOREIGN KEY (home_team_id) REFERENCES Teams ON DELETE NO ACTION,
    FOREIGN KEY (away_team_id) REFERENCES Teams ON DELETE NO ACTION,
    FOREIGN KEY (dateid) REFERENCES Dates ON DELETE NO ACTION
);

CREATE TABLE IF NOT EXISTS Stats (
    gameid BIGINT,
    tid BIGINT,
    score int,
    FOREIGN KEY (gameid) REFERENCES Games ON DELETE CASCADE,
    FOREIGN KEY (tid) REFERENCES Teams ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS Registers (
    tid BIGINT NOT NULL,
    tourid BIGINT NOT NULL,
    PRIMARY KEY (tid, tourid),
    FOREIGN KEY (tid) REFERENCES Teams ON DELETE CASCADE,
    FOREIGN KEY (tourid) REFERENCES Tournaments ON DELETE CASCADE
);

