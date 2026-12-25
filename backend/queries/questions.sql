-- name: ListPublishedQuestions :many
SELECT id, category_id, topic_id, difficulty, stem, options, correct_key, explanation, version
FROM questions
WHERE status = 'PUBLISHED' AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC
LIMIT $1;

-- name: GetActiveScoringProfile :one
SELECT * FROM scoring_profiles WHERE is_active = true LIMIT 1;
