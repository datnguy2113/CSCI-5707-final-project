-- Example analyses for Dat's final PostgreSQL schema.
-- is_boy = TRUE means boys/open; FALSE means explicitly girls division.

-- 1. Events with both boys/open and girls registrations.
SELECT t.tourid, t.name,
       COUNT(*) FILTER (WHERE tm.is_boy IS TRUE) AS boys_open_registrations,
       COUNT(*) FILTER (WHERE tm.is_boy IS FALSE) AS girls_registrations
FROM Tournaments t
JOIN Registers r ON r.tourid = t.tourid
JOIN Teams tm ON tm.tid = r.tid
GROUP BY t.tourid, t.name
HAVING COUNT(*) FILTER (WHERE tm.is_boy IS TRUE) > 0
   AND COUNT(*) FILTER (WHERE tm.is_boy IS FALSE) > 0
ORDER BY t.tourid;

-- 2. Compare game and score statistics by tournament and team category.
-- Each game has two Stats rows. Count distinct games rather than score rows.
SELECT t.tourid, t.name, tm.is_boy,
       COUNT(DISTINCT g.gameid) AS games,
       COUNT(DISTINCT tm.tid) AS teams_with_scores,
       ROUND(AVG(s.score), 2) AS mean_team_score
FROM Tournaments t
JOIN Games g ON g.tourid = t.tourid
JOIN Stats s ON s.gameid = g.gameid
JOIN Teams tm ON tm.tid = s.tid
GROUP BY t.tourid, t.name, tm.is_boy
ORDER BY t.tourid, tm.is_boy DESC;

-- 3. Games by actual calendar date.
SELECT t.name, d.year, d.month, d.day, COUNT(*) AS games
FROM Games g
JOIN Dates d ON d.dateid = g.dateid
JOIN Tournaments t ON t.tourid = g.tourid
GROUP BY t.tourid, t.name, d.year, d.month, d.day
ORDER BY d.year, d.month, d.day, t.name;
