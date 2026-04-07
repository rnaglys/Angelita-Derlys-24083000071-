package postgres

import (
	"context"
	"database/sql"
	"time"

	"backend/internal/domain"
)

type productRepo struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) domain.ProductRepository {
	return &productRepo{db}
}

func (r *productRepo) Fetch(ctx context.Context) ([]domain.Product, error) {
	query := `SELECT id, name, price, created_at, updated_at FROM products`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, nil
}

func (r *productRepo) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	query := `SELECT id, name, price, created_at, updated_at FROM products WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var p domain.Product
	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *productRepo) Store(ctx context.Context, p *domain.Product) error {
	query := `INSERT INTO products (name, price, created_at, updated_at) VALUES ($1, $2, $3, $4) RETURNING id`
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	err := r.db.QueryRowContext(ctx, query, p.Name, p.Price, p.CreatedAt, p.UpdatedAt).Scan(&p.ID)
	return err
}

func (r *productRepo) Update(ctx context.Context, p *domain.Product) error {
	query := `UPDATE products SET name = $1, price = $2, updated_at = $3 WHERE id = $4`
	p.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query, p.Name, p.Price, p.UpdatedAt, p.ID)
	return err
}

func (r *productRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
