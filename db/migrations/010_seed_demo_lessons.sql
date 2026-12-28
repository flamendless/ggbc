-- +goose Up
-- Demo published lessons so library shelf counts are visible in dev/CI.
INSERT INTO tbl_lessons (
    id, title, slug, description, preached_at, scripture_ref, bible_book, status
) VALUES
    ('seed-lesson-genesis-1', 'In the Beginning', 'in-the-beginning', 'God creates the heavens and the earth.', '2024-01-07 10:00:00', 'Genesis 1:1', 'GENESIS', 'PUBLISHED'),
    ('seed-lesson-psalms-1', 'The Lord Is My Shepherd', 'the-lord-is-my-shepherd', 'Comfort and care in Psalm 23.', '2024-02-11 10:00:00', 'Psalm 23:1', 'PSALMS', 'PUBLISHED'),
    ('seed-lesson-isaiah-1', 'A Virgin Shall Conceive', 'a-virgin-shall-conceive', 'The promise of Immanuel.', '2024-03-03 10:00:00', 'Isaiah 7:14', 'ISAIAH', 'PUBLISHED'),
    ('seed-lesson-romans-1', 'All Have Sinned', 'all-have-sinned', 'The universal need for grace.', '2024-04-14 10:00:00', 'Romans 3:23', 'ROMANS', 'PUBLISHED'),
    ('seed-lesson-romans-2', 'Grace Abounds', 'grace-abounds', 'Where sin increased, grace abounded.', '2024-05-05 10:00:00', 'Romans 5:20', 'ROMANS', 'PUBLISHED'),
    ('seed-lesson-john-1', 'God So Loved the World', 'god-so-loved-the-world', 'The heart of the gospel in John 3:16.', '2024-06-09 10:00:00', 'John 3:16', 'JOHN', 'PUBLISHED'),
    ('seed-lesson-matt-1', 'Blessed Are the Poor in Spirit', 'blessed-are-the-poor-in-spirit', 'Opening the Sermon on the Mount.', '2024-07-07 10:00:00', 'Matthew 5:3', 'MATTHEW', 'PUBLISHED'),
    ('seed-lesson-acts-1', 'Repent and Be Baptized', 'repent-and-be-baptized', 'Peter''s call at Pentecost.', '2024-08-11 10:00:00', 'Acts 2:38', 'ACTS', 'PUBLISHED'),
    ('seed-lesson-eph-1', 'Saved by Grace Through Faith', 'saved-by-grace-through-faith', 'Salvation is God''s gift.', '2024-09-01 10:00:00', 'Ephesians 2:8', 'EPHESIANS', 'PUBLISHED'),
    ('seed-lesson-eph-2', 'Walking in Good Works', 'walking-in-good-works', 'Grace produces a life of obedience.', '2024-10-06 10:00:00', 'Ephesians 2:10', 'EPHESIANS', 'PUBLISHED'),
    ('seed-lesson-gal-1', 'Justified by Faith', 'justified-by-faith', 'Abraham''s example in Galatians.', '2024-11-03 10:00:00', 'Galatians 3:11', 'GALATIANS', 'PUBLISHED'),
    ('seed-lesson-rev-1', 'Behold, I Am Coming Soon', 'behold-i-am-coming-soon', 'The hope of Christ''s return.', '2024-12-01 10:00:00', 'Revelation 22:20', 'REVELATION', 'PUBLISHED');

-- +goose Down
DELETE FROM tbl_lessons WHERE id LIKE 'seed-lesson-%';