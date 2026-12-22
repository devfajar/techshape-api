CREATE TABLE articles (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  category     TEXT NOT NULL,
  status       TEXT NOT NULL DEFAULT 'DRAFT'
               CHECK (status IN ('DRAFT','SCHEDULED','PUBLISHED','ARCHIVED','REJECTED')),
  published_at TIMESTAMPTZ,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE article_translations (
  article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  locale     TEXT NOT NULL CHECK (locale IN ('id','en')),
  slug       TEXT NOT NULL,
  title      TEXT NOT NULL,
  summary    TEXT NOT NULL,
  body       TEXT NOT NULL,
  PRIMARY KEY (article_id, locale),
  UNIQUE (locale, slug)
);