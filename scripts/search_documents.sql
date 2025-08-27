SELECT
    id,
    file_path,
    chunk,
    lemmatized_chunk,
    ts_rank_cd(d.fts, to_tsquery('english', 'lemmatizedQuery')) AS fts_rank,
    d.embedding <=> 'lemmatizedQueryVector' AS vector_distance
FROM
    documents d
WHERE
    d.fts @@ to_tsquery('english', 'lemmatizedQuery')
ORDER BY
    fts_rank DESC, vector_distance ASC
LIMIT 10
