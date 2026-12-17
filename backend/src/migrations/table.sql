DROP TABLE IF EXISTS Registers, Stats, Games, Teams, Divisions, Dates, Tournaments CASCADE;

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

INSERT INTO Tournaments (name)
VALUES ('2026 Shakopee Flag Football');

INSERT INTO Teams (name, is_boy)
VALUES
    ('K1-T1-Lime Green', TRUE),
    ('Flowers K-1st-T2-Green', TRUE),
    ('K1-T3-Blue', TRUE),
    ('K1-T4-Red', TRUE),
    ('K1-T5-Black', TRUE),
    ('2nd-3rd-T1-Neon Bolts', TRUE),
    ('2nd-3rd-T2-Grey', TRUE),
    ('2nd-3rd-T3-Hunter Green', TRUE),
    ('2nd-3rd-T4-Light Blue', TRUE),
    ('2nd-3rd-T5-White', TRUE),
    ('2nd-3rd-T6-Purple', TRUE),
    ('2nd-3rd-T7-Orange', TRUE),
    ('2nd-3rd-T8-Yellow', TRUE),
    ('Girls 4th-5th-T1-Pink', FALSE),
    ('Girls 4th-5th-T2-Purple', FALSE),
    ('Girls 4th-5th-T3-Red', FALSE),
    ('Girls 6th-8th-T1-Black', FALSE),
    ('Girls 6th-8th-T2-Lime Green', FALSE),
    ('Girls 6th-8th-T3-Orange', FALSE);

INSERT INTO Registers (tid, tourid)
SELECT tid, 1
FROM Teams;

INSERT INTO Divisions (min_age, max_age)
VALUES
    (5, 7),
    (7, 9),
    (9, 11),
    (11, 14);

INSERT INTO Dates (day, month, year)
VALUES
    (29, 8, 2026),
    (12, 9, 2026),
    (26, 9, 2026),
    (3, 10, 2026);

INSERT INTO Games (field, referee, dateid, divid, tourid, home_team_id, away_team_id)
VALUES
    (1, 'Reese B', 1, 2, 1, 6, 13),
    (2, 'Duane Bogne', 1, 2, 1, 7, 12),
    (3, 'Talen', 1, 2, 1, 8, 11),
    (4, 'Gianna Roberson', 1, 2, 1, 9, 10),
    (1, 'Reese B', 1, 2, 1, 6, 12),
    (2, 'Duane Bogne', 1, 2, 1, 13, 11),
    (3, 'Talen', 1, 2, 1, 7, 10),
    (4, 'Gianna Roberson', 1, 2, 1, 8, 9),
    (1, 'N/A', 1, 1, 1, 2, 5),
    (2, 'Duane Bogne', 1, 1, 1, 3, 4),
    (3, 'Talen', 1, 3, 1, 14, 15),
    (4, 'Gianna Roberson', 1, 4, 1, 17, 18),
    (1, 'N/A', 1, 1, 1, 1, 5),
    (2, 'Duane Bogne', 1, 1, 1, 2, 3),
    (3, 'Talen', 1, 3, 1, 14, 16),
    (4, 'Gianna Roberson', 1, 4, 1, 17, 19),
    (1, 'N/A', 1, 1, 1, 1, 4),
    (2, 'Duane Bogne', 1, 3, 1, 15, 16),
    (3, 'Gianna Roberson', 1, 4, 1, 18, 19),
    (1, 'Duane Bogne', 2, 2, 1, 6, 11),
    (2, 'Romere Lahr', 2, 2, 1, 12, 10),
    (3, 'Gianna Roberson', 2, 2, 1, 13, 9),
    (4, 'Talen Thomas', 2, 2, 1, 7, 8),
    (1, 'Duane Bogne', 2, 2, 1, 6, 10),
    (2, 'Romere Lahr', 2, 2, 1, 11, 9),
    (3, 'Gianna Roberson', 2, 2, 1, 12, 8),
    (4, 'Talen Thomas', 2, 2, 1, 13, 7),
    (1, 'Duane Bogne', 2, 1, 1, 4, 5),
    (2, 'Romere Lahr', 2, 3, 1, 14, 16),
    (3, 'Gianna Roberson', 2, 4, 1, 17, 19),
    (1, 'Duane Bogne', 2, 1, 1, 5, 3),
    (2, 'Romere Lahr', 2, 1, 1, 1, 2),
    (3, 'Gianna Roberson', 2, 3, 1, 14, 15),
    (4, 'Kaydence Brown', 2, 4, 1, 17, 18),
    (1, 'Duane Bogne', 2, 1, 1, 4, 2),
    (2, 'Romere Lahr', 2, 1, 1, 1, 3),
    (3, 'Gianna Roberson', 2, 3, 1, 15, 16),
    (4, 'Kaydence Brown', 2, 4, 1, 18, 19),
    (1, 'Duane Bogne', 3, 2, 1, 6, 9),
    (2, 'Kiiantes Todd', 3, 2, 1, 10, 8),
    (3, 'Garrett Blondin', 3, 2, 1, 11, 7),
    (4, 'Gianna Roberson', 3, 2, 1, 12, 13),
    (1, 'Duane Bogne', 3, 2, 1, 6, 7),
    (2, 'Kiiantes Todd', 3, 2, 1, 8, 13),
    (3, 'Romere Lahr', 3, 2, 1, 9, 12),
    (4, 'Gianna Roberson', 3, 2, 1, 10, 11),
    (1, 'Duane Bogne', 3, 2, 1, 6, 8),
    (2, 'Kiiantes Todd', 3, 2, 1, 9, 7),
    (3, 'Romere Lahr', 3, 2, 1, 10, 13),
    (4, 'Gianna Roberson', 3, 2, 1, 11, 12),
    (1, 'Duane Bogne', 3, 1, 1, 3, 4),
    (2, 'Kiiantes Todd', 3, 1, 1, 1, 2),
    (1, 'N/A', 3, 1, 1, 2, 5),
    (2, 'Duane Bogne', 3, 1, 1, 1, 3),
    (3, 'Romere Lahr', 3, 3, 1, 14, 16),
    (4, 'Kaydence Brown', 3, 4, 1, 17, 19),
    (1, 'Duane Bogne', 3, 1, 1, 1, 4),
    (2, 'Garrett Blondin', 3, 1, 1, 5, 3),
    (3, 'N/A', 3, 3, 1, 14, 15),
    (4, 'Gianna Roberson', 3, 4, 1, 17, 18),
    (1, 'Duane Bogne', 3, 1, 1, 1, 5),
    (2, 'Kiiantes Todd', 3, 1, 1, 4, 2),
    (3, 'N/A', 3, 3, 1, 15, 16),
    (4, 'Deonta Thomas', 3, 4, 1, 18, 19),
    (1, 'Duane Bogne', 3, 1, 1, 4, 5),
    (2, 'Kiiantes Todd', 3, 1, 1, 2, 3),
    (NULL, 'Duane Bogne', 4, 2, 1, 7, 8),
    (NULL, 'Kiiantes Todd', 4, 2, 1, 9, 10),
    (NULL, 'Damarion White', 4, 2, 1, 11, 12),
    (NULL, 'Kaydence Brown', 4, 2, 1, 13, 6),
    (NULL, 'Deonta', 4, 4, 1, 17, 19),
    (NULL, 'Duane Bogne', 4, 2, 1, 13, 7),
    (NULL, 'Damarion White', 4, 2, 1, 11, 9),
    (NULL, 'Deonta', 4, 4, 1, 18, 17),
    (NULL, 'Talen', 4, 3, 1, 14, 15),
    (NULL, 'Talen', 4, 1, 1, 1, 3),
    (NULL, 'Duane Bogne', 4, 2, 1, 13, 9),
    (NULL, 'Romere', 4, 1, 1, 4, 5),
    (NULL, 'Kiiantes Todd', 4, 1, 1, 2, 1),
    (NULL, 'Duane Bogne', 4, 3, 1, 16, 14),
    (NULL, 'Romere Talen', 4, 1, 1, 2, 5);

INSERT INTO Stats (score, gameid, tid)
VALUES
    (13, 1, 6), (18, 1, 13),
    (19, 2, 7), (0, 2, 12),
    (0, 3, 8), (6, 3, 11),
    (19, 4, 9), (0, 4, 10),
    (12, 5, 6), (14, 5, 12),
    (22, 6, 13), (16, 6, 11),
    (16, 7, 7), (0, 7, 10),
    (0, 8, 8), (20, 8, 9),
    (8, 9, 2), (6, 9, 5),
    (7, 10, 3), (7, 10, 4),
    (20, 11, 14), (7, 11, 15),
    (20, 12, 17), (8, 12, 18),
    (20, 13, 1), (6, 13, 5),
    (23, 14, 2), (7, 14, 3),
    (18, 15, 14), (19, 15, 16),
    (19, 16, 17), (12, 16, 19),
    (16, 17, 1), (16, 17, 4),
    (0, 18, 15), (14, 18, 16),
    (20, 19, 18), (6, 19, 19),
    (12, 20, 6), (12, 20, 11),
    (6, 21, 12), (12, 21, 10),
    (6, 22, 13), (12, 22, 9),
    (20, 23, 7), (12, 23, 8),
    (14, 24, 6), (12, 24, 10),
    (12, 25, 11), (16, 25, 9),
    (8, 26, 12), (6, 26, 8),
    (13, 27, 13), (12, 27, 7),
    (12, 28, 4), (8, 28, 5),
    (0, 29, 14), (18, 29, 16),
    (14, 30, 17), (6, 30, 19),
    (14, 31, 5), (0, 31, 3),
    (0, 32, 1), (12, 32, 2),
    (6, 33, 14), (12, 33, 15),
    (13, 34, 17), (14, 34, 18),
    (12, 35, 4), (0, 35, 2),
    (6, 36, 1), (0, 36, 3),
    (6, 37, 15), (20, 37, 16),
    (22, 38, 18), (6, 38, 19),
    (13, 39, 6), (22, 39, 9),
    (7, 40, 10), (19, 40, 8),
    (12, 41, 11), (14, 41, 7),
    (6, 42, 12), (21, 42, 13),
    (6, 43, 6), (12, 43, 7),
    (12, 44, 8), (20, 44, 13),
    (14, 45, 9), (6, 45, 12),
    (0, 46, 10), (7, 46, 11),
    (12, 47, 6), (14, 47, 8),
    (18, 48, 9), (19, 48, 7),
    (6, 49, 10), (19, 49, 13),
    (28, 50, 11), (20, 50, 12),
    (0, 51, 3), (19, 51, 4),
    (6, 52, 1), (19, 52, 2),
    (6, 53, 2), (8, 53, 5),
    (7, 54, 1), (8, 54, 3),
    (6, 55, 14), (18, 55, 16),
    (13, 56, 17), (13, 56, 19),
    (0, 57, 1), (12, 57, 4),
    (26, 58, 5), (20, 58, 3),
    (7, 59, 14), (0, 59, 15),
    (18, 60, 17), (23, 60, 18),
    (14, 61, 1), (28, 61, 5),
    (12, 62, 4), (14, 62, 2),
    (0, 63, 15), (7, 63, 16),
    (32, 64, 18), (16, 64, 19),
    (6, 65, 4), (24, 65, 5),
    (19, 66, 2), (6, 66, 3),
    (23, 67, 7), (12, 67, 8),
    (18, 68, 9), (12, 68, 10),
    (12, 69, 11), (6, 69, 12),
    (19, 70, 13), (14, 70, 6),
    (34, 71, 17), (14, 71, 19),
    (13, 72, 13), (12, 72, 7),
    (12, 73, 11), (20, 73, 9),
    (18, 74, 18), (27, 74, 17),
    (7, 75, 14), (0, 75, 15),
    (16, 76, 1), (12, 76, 3),
    (7, 77, 13), (18, 77, 9),
    (6, 78, 4), (8, 78, 5),
    (14, 79, 2), (6, 79, 1),
    (18, 80, 16), (12, 80, 14),
    (12, 81, 2), (18, 81, 5);
