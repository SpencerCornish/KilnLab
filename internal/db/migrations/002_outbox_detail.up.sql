-- What the worker actually did with a notification, for the admin log:
-- which channel/thread it went to, whether the card was posted, edited or
-- left alone, or why nothing was sent. NULL for rows sent before this column.
ALTER TABLE notification_outbox ADD COLUMN detail TEXT;
