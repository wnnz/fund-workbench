package store

import "context"

func (s *Store) ListAIBlockedTerms(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT term FROM ai_blocked_terms ORDER BY position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	terms := []string{}
	for rows.Next() {
		var term string
		if err := rows.Scan(&term); err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	return terms, rows.Err()
}

func (s *Store) ReplaceAIBlockedTerms(ctx context.Context, terms []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('fundanalysis:ai-blocked-terms'))`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM ai_blocked_terms`); err != nil {
		return err
	}
	for position, term := range terms {
		if _, err = tx.ExecContext(ctx, `INSERT INTO ai_blocked_terms(term,position) VALUES($1,$2)`, term, position); err != nil {
			return err
		}
	}
	return tx.Commit()
}
