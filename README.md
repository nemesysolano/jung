
## Combining tsvector, tsquery and pgvector for RAG #
Combining PostgreSQL's tsvector, tsquery, and pgvector for Retrieval Augmented Generation (RAG) involves implementing a hybrid search strategy that leverages both full-text search and semantic similarity.
## Database Setup ##

1. Enable pgvector: Install and enable the pgvector extension in your PostgreSQL database.
```sql
    CREATE EXTENSION IF NOT EXISTS vector;
```    

2. Create a Table with Relevant Columns: Include columns for your document content, a tsvector column for full-text search, and a vector column for embeddings.
```sql
    CREATE TABLE documents (
        id BIGSERIAL PRIMARY KEY,
        content TEXT NOT NULL,
        fts TSVECTOR GENERATED ALWAYS AS (to_tsvector('english', content)) STORED,
        embedding VECTOR(1024) -- N is the dimension of your embedding model
    );
```

3. Create Indexes: Optimize search performance by creating a GIN index on the tsvector column and an HNSW index on the vector column.
```sql

    CREATE INDEX ON documents USING gin (fts);
    CREATE INDEX ON documents USING hnsw (embedding vector_cosine_ops);
```    
4. Data Ingestion:
Generate Embeddings: For each document, generate an embedding using a pre-trained embedding model (e.g., OpenAI's embeddings, Cohere Embed). Store these embeddings in the embedding column.

5. Hybrid Search Implementation:
-  User Query Processing:
    - Convert the user's natural language query into a tsquery for full-text search.
    - Generate an embedding of the user's query using the same embedding model used for document embeddings.

- Execute Hybrid Query: Combine the full-text search and vector similarity search in a single query. A common approach is to use a FULL OUTER JOIN or UNION to combine results from both searches, and then apply a ranking mechanism like Reciprocal Rank Fusion (RRF) to merge and re-rank the results.

```sql
    SELECT
        d.content,
        ts_rank_cd(d.fts, to_tsquery('english', 'your_tsquery')) AS fts_rank,
        d.embedding <=> 'your_query_embedding' AS vector_distance
    FROM
        documents d
    WHERE
        d.fts @@ to_tsquery('english', 'your_tsquery')
    ORDER BY
        fts_rank DESC, vector_distance ASC
    LIMIT 10; -- Adjust limit as needed
```    
This example shows a basic combined query. For more sophisticated merging and ranking, consider implementing RRF or similar techniques in your application logic.
4. RAG Integration:
Retrieve Top Results: The hybrid search returns a set of relevant document chunks.
Augment LLM Prompt: Pass these retrieved chunks as context to your Large Language Model (LLM) when generating a response to the user's query. This allows the LLM to provide more accurate and grounded answers based on the specific information retrieved

## [TS Query Tutorial](https://iniakunhuda.medium.com/postgresql-full-text-search-a-powerful-alternative-to-elasticsearch-for-small-to-medium-d9524e001fe0) ##

## Ollama Tooling ##
[How to Implement LLM Tool-calling with Go and Ollama](https://dev.to/calvinmclean/how-to-implement-llm-tool-calling-with-go-and-ollama-237g)
[Tool Calling with Ollama](https://www.ibm.com/think/tutorials/local-tool-calling-ollama-granite)

