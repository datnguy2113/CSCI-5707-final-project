DROP TABLE IF EXISTS Stats, Games, Teams, Divisions, Tournaments CASCADE;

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
    away_team_id BIGint,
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
    tid BIGINT,
    tourid BIGINT, 
    FOREIGN KEY (tid) REFERENCES Teams ON DELETE CASCADE,
    FOREIGN KEY (tourid) REFERENCES Tournaments ON DELETE CASCADE
)

INSERT INTO Tournaments (name)
VALUES ('2026 Shakopee Flag Football');

INSERT INTO Teams (name)
VALUES
    ('K1-T1-Lime Green'),                    -- 1
    ('Flowers K-1st-T2-Green'),              -- 2
    ('K1-T3-Blue'),                          -- 3
    ('K1-T4-Red'),                           -- 4
    ('K1-T5-Black'),                         -- 5
    ('2nd-3rd-T1-Neon Bolts'),               -- 6
    ('2nd-3rd-T2-Grey'),                     -- 7
    ('2nd-3rd-T3-Hunter Green (Mean Green)'),-- 8
    ('2nd-3rd-T4-Light Blue'),               -- 9
    ('2nd-3rd-T5-White'),                    -- 10
    ('2nd-3rd-T6-Purple'),                   -- 11
    ('2nd-3rd-T7-Orange'),                   -- 12
    ('2nd-3rd-T8-Yellow'),                   -- 13
    ('Girls 4th-5th-T1-Pink'),               -- 14
    ('Girls 4th-5th-T2-Purple'),             -- 15
    ('Girls 4th-5th-T3-Red'),                -- 16
    ('Girls 6th-8th-T1-Black'),              -- 17
    ('Girls 6th-8th-T2-Lime Green'),         -- 18
    ('Girls 6th-8th-T3-Orange');             -- 19

INSERT INTO Divisions (min_age, max_age)
VALUES
    (5, 7),    -- 1: K-1st
    (7, 9),    -- 2: 2nd-3rd
    (9, 11),   -- 3: Girls 4th-5th
    (11, 14);  -- 4: Girls 6th-8th

INSERT INTO Games (field, referee, date, divid, tourid, home_team_id, away_team_id)
VALUES
    -- 8/29/2026
    (1, 'Reese B', '8/29/2026', 2, 1, 6, 13),           -- 1
    (2, 'Duane Bogne', '8/29/2026', 2, 1, 7, 12),       -- 2
    (3, 'Talen', '8/29/2026', 2, 1, 8, 11),             -- 3
    (4, 'Gianna Roberson', '8/29/2026', 2, 1, 9, 10),   -- 4
    (1, 'Reese B', '8/29/2026', 2, 1, 6, 12),           -- 5
    (2, 'Duane Bogne', '8/29/2026', 2, 1, 13, 11),      -- 6
    (3, 'Talen', '8/29/2026', 2, 1, 7, 10),             -- 7
    (4, 'Gianna Roberson', '8/29/2026', 2, 1, 8, 9),    -- 8
    (1, 'N/A', '8/29/2026', 1, 1, 2, 5),                -- 9
    (2, 'Duane Bogne', '8/29/2026', 1, 1, 3, 4),        -- 10
    (3, 'Talen', '8/29/2026', 3, 1, 14, 15),            -- 11
    (4, 'Gianna Roberson', '8/29/2026', 4, 1, 17, 18),  -- 12
    (1, 'N/A', '8/29/2026', 1, 1, 1, 5),                -- 13
    (2, 'Duane Bogne', '8/29/2026', 1, 1, 2, 3),        -- 14
    (3, 'Talen', '8/29/2026', 3, 1, 14, 16),            -- 15
    (4, 'Gianna Roberson', '8/29/2026', 4, 1, 17, 19),  -- 16
    (1, 'N/A', '8/29/2026', 1, 1, 1, 4),                -- 17
    (2, 'Duane Bogne', '8/29/2026', 3, 1, 15, 16),      -- 18
    (3, 'Gianna Roberson', '8/29/2026', 4, 1, 18, 19),  -- 19
    -- 9/12/2026
    (1, 'Duane Bogne', '9/12/2026', 2, 1, 6, 11),       -- 20
    (2, 'Romere Lahr', '9/12/2026', 2, 1, 12, 10),      -- 21
    (3, 'Gianna Roberson', '9/12/2026', 2, 1, 13, 9),   -- 22
    (4, 'Talen Thomas', '9/12/2026', 2, 1, 7, 8),       -- 23
    (1, 'Duane Bogne', '9/12/2026', 2, 1, 6, 10),       -- 24
    (2, 'Romere Lahr', '9/12/2026', 2, 1, 11, 9),       -- 25
    (3, 'Gianna Roberson', '9/12/2026', 2, 1, 12, 8),   -- 26
    (4, 'Talen Thomas', '9/12/2026', 2, 1, 13, 7),      -- 27
    (1, 'Duane Bogne', '9/12/2026', 1, 1, 4, 5),        -- 28
    (2, 'Romere Lahr', '9/12/2026', 3, 1, 14, 16),      -- 29
    (3, 'Gianna Roberson', '9/12/2026', 4, 1, 17, 19),  -- 30
    (1, 'Duane Bogne', '9/12/2026', 1, 1, 5, 3),        -- 31
    (2, 'Romere Lahr', '9/12/2026', 1, 1, 1, 2),        -- 32
    (3, 'Gianna Roberson', '9/12/2026', 3, 1, 14, 15),  -- 33
    (4, 'Kaydence Brown', '9/12/2026', 4, 1, 17, 18),   -- 34
    (1, 'Duane Bogne', '9/12/2026', 1, 1, 4, 2),        -- 35
    (2, 'Romere Lahr', '9/12/2026', 1, 1, 1, 3),        -- 36
    (3, 'Gianna Roberson', '9/12/2026', 3, 1, 15, 16),  -- 37
    (4, 'Kaydence Brown', '9/12/2026', 4, 1, 18, 19),   -- 38
    -- 9/26/2026
    (1, 'Duane Bogne', '9/26/2026', 2, 1, 6, 9),        -- 39
    (2, 'Kiiantes Todd', '9/26/2026', 2, 1, 10, 8),     -- 40
    (3, 'Garrett Blondin', '9/26/2026', 2, 1, 11, 7),   -- 41
    (4, 'Gianna Roberson', '9/26/2026', 2, 1, 12, 13),  -- 42
    (1, 'Duane Bogne', '9/26/2026', 2, 1, 6, 7),        -- 43
    (2, 'Kiiantes Todd', '9/26/2026', 2, 1, 8, 13),     -- 44
    (3, 'Romere Lahr', '9/26/2026', 2, 1, 9, 12),       -- 45
    (4, 'Gianna Roberson', '9/26/2026', 2, 1, 10, 11),  -- 46
    (1, 'Duane Bogne', '9/26/2026', 2, 1, 6, 8),        -- 47
    (2, 'Kiiantes Todd', '9/26/2026', 2, 1, 9, 7),      -- 48
    (3, 'Romere Lahr', '9/26/2026', 2, 1, 10, 13),      -- 49
    (4, 'Gianna Roberson', '9/26/2026', 2, 1, 11, 12),  -- 50
    (1, 'Duane Bogne', '9/26/2026', 1, 1, 3, 4),        -- 51
    (2, 'Kiiantes Todd', '9/26/2026', 1, 1, 1, 2),      -- 52
    (1, 'N/A', '9/26/2026', 1, 1, 2, 5),                -- 53
    (2, 'Duane Bogne', '9/26/2026', 1, 1, 1, 3),        -- 54
    (3, 'Romere Lahr', '9/26/2026', 3, 1, 14, 16),      -- 55
    (4, 'Kaydence Brown', '9/26/2026', 4, 1, 17, 19),   -- 56
    (1, 'Duane Bogne', '9/26/2026', 1, 1, 1, 4),        -- 57
    (2, 'Garrett Blondin', '9/26/2026', 1, 1, 5, 3),    -- 58
    (3, 'N/A', '9/26/2026', 3, 1, 14, 15),              -- 59
    (4, 'Gianna Roberson', '9/26/2026', 4, 1, 17, 18),  -- 60
    (1, 'Duane Bogne', '9/26/2026', 1, 1, 1, 5),        -- 61
    (2, 'Kiiantes Todd', '9/26/2026', 1, 1, 4, 2),      -- 62
    (3, 'N/A', '9/26/2026', 3, 1, 15, 16),              -- 63
    (4, 'Deonta Thomas', '9/26/2026', 4, 1, 18, 19),    -- 64
    (1, 'Duane Bogne', '9/26/2026', 1, 1, 4, 5),        -- 65
    (2, 'Kiiantes Todd', '9/26/2026', 1, 1, 2, 3),      -- 66
    -- 10/3/2026
    (NULL, 'Duane Bogne', '10/3/2026', 2, 1, 7, 8),     -- 67
    (NULL, 'Kiiantes Todd', '10/3/2026', 2, 1, 9, 10),  -- 68
    (NULL, 'Damarion White', '10/3/2026', 2, 1, 11, 12),-- 69
    (NULL, 'Kaydence Brown', '10/3/2026', 2, 1, 13, 6), -- 70
    (NULL, 'Deonta', '10/3/2026', 4, 1, 17, 19),        -- 71
    (NULL, 'Duane Bogne', '10/3/2026', 2, 1, 13, 7),    -- 72
    (NULL, 'Damarion White', '10/3/2026', 2, 1, 11, 9), -- 73
    (NULL, 'Deonta', '10/3/2026', 4, 1, 18, 17),        -- 74
    (NULL, 'Talen', '10/3/2026', 3, 1, 14, 15),         -- 75
    (NULL, 'Talen', '10/3/2026', 1, 1, 1, 3),           -- 76
    (NULL, 'Duane Bogne', '10/3/2026', 2, 1, 13, 9),    -- 77
    (NULL, 'Romere', '10/3/2026', 1, 1, 4, 5),          -- 78
    (NULL, 'Kiiantes Todd', '10/3/2026', 1, 1, 2, 1),   -- 79
    (NULL, 'Duane Bogne', '10/3/2026', 3, 1, 16, 14),   -- 80
    (NULL, 'Romere Talen', '10/3/2026', 1, 1, 2, 5);    -- 81

INSERT INTO Stats (score, gameid, tid)
VALUES
    -- 8/29/2026
    (13, 1, 6),
    (18, 1, 13),
    (19, 2, 7),
    (0, 2, 12),
    (0, 3, 8),
    (6, 3, 11),
    (19, 4, 9),
    (0, 4, 10),
    (12, 5, 6),
    (14, 5, 12),
    (22, 6, 13),
    (16, 6, 11),
    (16, 7, 7),
    (0, 7, 10),
    (0, 8, 8),
    (20, 8, 9),
    (8, 9, 2),
    (6, 9, 5),
    (7, 10, 3),
    (7, 10, 4),
    (20, 11, 14),
    (7, 11, 15),
    (20, 12, 17),
    (8, 12, 18),
    (20, 13, 1),
    (6, 13, 5),
    (23, 14, 2),
    (7, 14, 3),
    (18, 15, 14),
    (19, 15, 16),
    (19, 16, 17),
    (12, 16, 19),
    (16, 17, 1),
    (16, 17, 4),
    (0, 18, 15),
    (14, 18, 16),
    (20, 19, 18),
    (6, 19, 19),
    -- 9/12/2026
    (12, 20, 6),
    (12, 20, 11),
    (6, 21, 12),
    (12, 21, 10),
    (6, 22, 13),
    (12, 22, 9),
    (20, 23, 7),
    (12, 23, 8),
    (14, 24, 6),
    (12, 24, 10),
    (12, 25, 11),
    (16, 25, 9),
    (8, 26, 12),
    (6, 26, 8),
    (13, 27, 13),
    (12, 27, 7),
    (12, 28, 4),
    (8, 28, 5),
    (0, 29, 14),
    (18, 29, 16),
    (14, 30, 17),
    (6, 30, 19),
    (14, 31, 5),
    (0, 31, 3),
    (0, 32, 1),
    (12, 32, 2),
    (6, 33, 14),
    (12, 33, 15),
    (13, 34, 17),
    (14, 34, 18),
    (12, 35, 4),
    (0, 35, 2),
    (6, 36, 1),
    (0, 36, 3),
    (6, 37, 15),
    (20, 37, 16),
    (22, 38, 18),
    (6, 38, 19),
    -- 9/26/2026
    (13, 39, 6),
    (22, 39, 9),
    (7, 40, 10),
    (19, 40, 8),
    (12, 41, 11),
    (14, 41, 7),
    (6, 42, 12),
    (21, 42, 13),
    (6, 43, 6),
    (12, 43, 7),
    (12, 44, 8),
    (20, 44, 13),
    (14, 45, 9),
    (6, 45, 12),
    (0, 46, 10),
    (7, 46, 11),
    (12, 47, 6),
    (14, 47, 8),
    (18, 48, 9),
    (19, 48, 7),
    (6, 49, 10),
    (19, 49, 13),
    (28, 50, 11),
    (20, 50, 12),
    (0, 51, 3),
    (19, 51, 4),
    (6, 52, 1),
    (19, 52, 2),
    (6, 53, 2),
    (8, 53, 5),
    (7, 54, 1),
    (8, 54, 3),
    (6, 55, 14),
    (18, 55, 16),
    (13, 56, 17),
    (13, 56, 19),
    (0, 57, 1),
    (12, 57, 4),
    (26, 58, 5),
    (20, 58, 3),
    (7, 59, 14),
    (0, 59, 15),
    (18, 60, 17),
    (23, 60, 18),
    (14, 61, 1),
    (28, 61, 5),
    (12, 62, 4),
    (14, 62, 2),
    (0, 63, 15),
    (7, 63, 16),
    (32, 64, 18),
    (16, 64, 19),
    (6, 65, 4),
    (24, 65, 5),
    (19, 66, 2),
    (6, 66, 3),
    -- 10/3/2026
    (23, 67, 7),
    (12, 67, 8),
    (18, 68, 9),
    (12, 68, 10),
    (12, 69, 11),
    (6, 69, 12),
    (19, 70, 13),
    (14, 70, 6),
    (34, 71, 17),
    (14, 71, 19),
    (13, 72, 13),
    (12, 72, 7),
    (12, 73, 11),
    (20, 73, 9),
    (18, 74, 18),
    (27, 74, 17),
    (7, 75, 14),
    (0, 75, 15),
    (16, 76, 1),
    (12, 76, 3),
    (7, 77, 13),
    (18, 77, 9),
    (6, 78, 4),
    (8, 78, 5),
    (14, 79, 2),
    (6, 79, 1),
    (18, 80, 16),
    (12, 80, 14),
    (12, 81, 2),
    (18, 81, 5);
