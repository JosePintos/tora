-- CountFirstReviewsSince runs every time new cards are listed. The log only
-- grows, and idx_reviews_user_id_card_id_reviewed_at has card_id before
-- reviewed_at, so it can't jump to one user's reviews of today. This one can.
CREATE INDEX idx_reviews_user_id_reviewed_at ON reviews(user_id, reviewed_at);
