-- Rebuilds the "Blunders or Comments" collection from scratch:
--   your own decisions (player 1) that lost more than 0.080 equity,
--   plus every position you commented or flagged.
-- Error columns are in thousandths of equity. Comments of origin 'xg' came with the match files.
BEGIN;

INSERT INTO collection (name, description)
SELECT 'Blunders or Comments', 'Built by make-blunders.sh'
WHERE NOT EXISTS (SELECT 1 FROM collection WHERE name = 'Blunders or Comments');

DELETE FROM collection_position
WHERE collection_id = (SELECT id FROM collection WHERE name = 'Blunders or Comments');

INSERT INTO collection_position (collection_id, position_id, sort_order)
SELECT (SELECT id FROM collection WHERE name = 'Blunders or Comments'),
       id,
       row_number() OVER (ORDER BY id) - 1
FROM (
    SELECT position_id AS id FROM move WHERE player = 1 AND decision_error_mp > 80
    UNION
    SELECT position_id FROM comment WHERE origin != 'xg'
    UNION
    SELECT id FROM position WHERE flagged = 1
)
WHERE id IN (SELECT id FROM position);

COMMIT;

SELECT 'Blunders or Comments: ' || count(*) || ' positions'
FROM collection_position
WHERE collection_id = (SELECT id FROM collection WHERE name = 'Blunders or Comments');
