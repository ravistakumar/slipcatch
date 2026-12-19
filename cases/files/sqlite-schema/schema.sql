-- Library schema with a few rows and a report query.
CREATE TABLE authors (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE books (
  id INTEGER PRIMARY KEY,
  author_id INTEGER NOT NULL REFERENCES authors(id),
  title TEXT NOT NULL,
  year INTEGER CHECK (year BETWEEN 1400 AND 2100)
);

INSERT INTO authors (id, name) VALUES (1, 'Ada Lane'), (2, 'Ben Okafor');
INSERT INTO books (author_id, title, year) VALUES
  (1, 'Rivers of Glass', 1998),
  (1, 'The Long Field', 2004),
  (2, 'Salt and Iron', 2011);

SELECT a.name, count(b.id) AS books, max(b.year) AS latest
FROM authors AS a
LEFT JOIN books AS b ON b.author_id = a.id
GROUP BY a.id
ORDER BY books DESC, a.name;
