BEGIN;

-- A friendship pair is unchanged by reversing its participants.
CREATE UNIQUE INDEX "friendships_pair_unique" ON "friendships" (
  (LEAST("requester_id", "addressee_id")),
  (GREATEST("requester_id", "addressee_id"))
);

COMMIT;
