package repository

import (
	"jung/model"

	"github.com/go-pg/pg/v10"
	"github.com/pgvector/pgvector-go"
)

type DocumentRepository interface {
	Create(doc *model.Document) (uint64, error)
	Search(lemmatizedQueryEmbedding []float32, lemmatizedQuery string) ([]model.RetrievedDocumentDTO, error)
	DeleteAllDocuments() error
	CountAllDocuments() (int, error)
	GetDb() *DatabaseStruct
}

type DocumentRepositoryImpl struct {
	Db *DatabaseStruct
}

func NewDocumentRepository(db *DatabaseStruct) DocumentRepository {
	return &DocumentRepositoryImpl{
		Db: db,
	}
}

func (repo *DocumentRepositoryImpl) Create(doc *model.Document) (uint64, error) {
	connection, err := repo.Db.Connect()
	if err != nil {
		return 0, err
	}
	defer connection.Close()

	return repo.CreateUsingConnection(doc, connection)
}

func (repo *DocumentRepositoryImpl) CreateUsingConnection(doc *model.Document, connection *pg.DB) (uint64, error) {
	_, err := connection.Model(doc).Returning("id").Insert()
	if err != nil {
		return 0, err
	}

	return doc.ID, nil
}

func (repo *DocumentRepositoryImpl) Search(lemmatizedQueryEmbedding []float32, lemmatizedQuery string) ([]model.RetrievedDocumentDTO, error) {
	connection, err := repo.Db.Connect()
	if err != nil {
		return nil, err
	}
	defer connection.Close()

	lemmatizedQueryVector := pgvector.NewVector(lemmatizedQueryEmbedding)
	var results []model.RetrievedDocumentDTO

	query := `
		SELECT
			id,
			file_path,
			chunk,
			lemmatized_chunk,
			ts_rank_cd(d.fts, to_tsquery('english', ?)) AS rank,
			d.embedding <=> ? AS vector_distance
		FROM
			documents d
		WHERE
			d.fts @@ to_tsquery('english', ?)
		ORDER BY
			rank DESC, vector_distance ASC
		LIMIT ?
	`

	_, err = connection.Query(
		&results,
		query,
		lemmatizedQuery,       // for to_tsquery in SELECT, WHERE, and ORDER BY
		lemmatizedQueryVector, // for embedding comparison
		lemmatizedQuery,       // for WHERE
		repo.Db.Environment.OllamaTopK,
	)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (repo *DocumentRepositoryImpl) DeleteAllDocuments() error {
	connection, err := repo.Db.Connect()
	if err != nil {
		return err
	}
	defer connection.Close()

	_, err = connection.Exec("DELETE FROM documents")
	return err
}

func (repo *DocumentRepositoryImpl) CountAllDocuments() (int, error) {
	connection, err := repo.Db.Connect()
	if err != nil {
		return 0, err
	}
	defer connection.Close()

	var count int
	count, err = connection.Model(&model.Document{}).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (repo *DocumentRepositoryImpl) GetDb() *DatabaseStruct {
	return repo.Db
}
