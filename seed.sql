WITH a AS (
  INSERT INTO articles (category, status, published_at)
  VALUES ('Industry', 'PUBLISHED', now())
  RETURNING id
)
INSERT INTO article_translations (article_id, locale, slug, title, summary, body)
SELECT id, 'id', 'artikel-pertama', 'Artikel pertama Techshape', 'Ringkasan artikel contoh.', 'Ini isi artikel contoh.' FROM a
UNION ALL
SELECT id, 'en', 'first-story', 'Techshape first story', 'A sample story summary.', 'This is the sample story body.' FROM a;