-- name: ListBoards :many
SELECT id,
       title,
       CAST(IFNULL(description, '') AS TEXT) AS description
FROM boards
ORDER BY created_at ASC;

-- name: GetBoard :one
SELECT id,
       title,
       CAST(IFNULL(description, '') AS TEXT) AS description
FROM boards
WHERE id = ?;

-- name: ListsForBoard :many
SELECT id,
       title,
       position
FROM lists
WHERE board_id = ?
ORDER BY position;

-- name: CardsForBoard :many
SELECT c.id,
       c.list_id,
       c.title,
       CAST(IFNULL(c.description, '') AS TEXT) AS description,
       CAST(IFNULL(c.assignee_id, '') AS TEXT) AS assignee_id,
       c.position,
       c.completed != 0 AS completed
FROM cards c
JOIN lists l ON l.id = c.list_id
WHERE l.board_id = ?
ORDER BY l.position, c.position;

-- name: TagsForBoard :many
SELECT ct.card_id,
       t.id AS tag_id,
       t.name,
       t.color
FROM card_tags ct
JOIN cards c ON c.id = ct.card_id
JOIN lists l ON l.id = c.list_id
JOIN tags t ON t.id = ct.tag_id
WHERE l.board_id = ?
ORDER BY t.name;

-- name: CommentsForBoard :many
SELECT cm.card_id,
       cm.id,
       cm.user_id,
       cm.text,
       cm.created_at
FROM comments cm
JOIN cards c ON c.id = cm.card_id
JOIN lists l ON l.id = c.list_id
WHERE l.board_id = ?
ORDER BY cm.created_at;

-- name: ListUsers :many
SELECT id,
       name
FROM users
ORDER BY name;

-- name: ListTags :many
SELECT id,
       name,
       color
FROM tags
ORDER BY name;

-- name: UpdateCardPosition :exec
UPDATE cards
SET position = ?
WHERE id = ?;

-- name: UpdateCardListAndPosition :exec
UPDATE cards
SET list_id = ?,
    position = ?
WHERE id = ?;
