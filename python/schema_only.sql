-- DDL only from backend/src/migrations/table.sql (Git blob 052765c4e516c64ebc89a477efe67b6f0d758577).
-- Use in a fresh database; does not drop tables or insert the old seed.
CREATE TABLE IF NOT EXISTS Tournaments (
    tourid BIGINT GENERATED ALWAYS AS IDENTITY,
    name TEXT,
    PRIMARY KEY (tourid)
);

CREATE TABLE IF NOT EXISTS Teams (
    tid BIGINT GENERATED ALWAYS AS IDENTITY,
    name TEXT,
    PRIMARY KEY (tid)
);

CREATE TABLE IF NOT EXISTS Divisions (
    divid BIGINT GENERATED ALWAYS AS IDENTITY,
    min_age int,
    max_age int,
    PRIMARY KEY (divid)
);

CREATE TABLE IF NOT EXISTS Games (
    gameid BIGINT GENERATED ALWAYS AS IDENTITY,
    field int,
    referee TEXT,
    divid BIGINT NOT NULL,
    date Date,
    tourid BIGINT NOT NULL,
    home_team_id BIGINT,
    away_team_id BIGINT,
    PRIMARY KEY (gameid),
    FOREIGN KEY (divid) REFERENCES Divisions ON DELETE NO ACTION,
    FOREIGN KEY (tourid) REFERENCES Tournaments ON DELETE NO ACTION,
    FOREIGN KEY (home_team_id) REFERENCES Teams ON DELETE NO ACTION,
    FOREIGN KEY (away_team_id) REFERENCES Teams ON DELETE NO ACTION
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

