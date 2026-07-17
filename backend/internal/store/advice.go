package store

import "context"

func (s *Store) ListFundCodesForDeepAnalysis(ctx context.Context, freshnessDays int) ([]string, error) {
	if freshnessDays < 1 {
		freshnessDays = 7
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT f.code
		FROM funds f
		WHERE NOT EXISTS (
			SELECT 1 FROM analysis_snapshots a
			WHERE a.fund_id=f.id AND a.created_at>=NOW()-($1 * INTERVAL '1 day')
		)
		ORDER BY f.code`, freshnessDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		result = append(result, code)
	}
	return result, rows.Err()
}

func (s *Store) ListAnalysisCandidateCodes(ctx context.Context, perCategory int) ([]string, error) {
	if perCategory < 1 || perCategory > 10 {
		perCategory = 5
	}
	rows, err := s.db.QueryContext(ctx, `
		WITH latest_rankings AS (
			SELECT DISTINCT ON (fund_id) fund_id,as_of,return_1y
			FROM ranking_snapshots ORDER BY fund_id,as_of DESC
		), family_candidates AS (
			SELECT DISTINCT ON (COALESCE(NULLIF(f.family_key,''),f.code))
				f.code,f.category,r.return_1y
			FROM funds f
			JOIN latest_rankings r ON r.fund_id=f.id
			LEFT JOIN LATERAL (SELECT as_of FROM analysis_snapshots a WHERE a.fund_id=f.id ORDER BY as_of DESC LIMIT 1) a ON TRUE
			WHERE f.category IN ('股票型','混合型','债券型','指数型','QDII','FOF')
				AND r.as_of>=CURRENT_DATE-10
				AND r.return_1y BETWEEN -.2 AND 1
				AND (a.as_of IS NULL OR a.as_of<CURRENT_DATE-10)
			ORDER BY COALESCE(NULLIF(f.family_key,''),f.code),r.return_1y DESC NULLS LAST
		), category_candidates AS (
			SELECT code,category,ROW_NUMBER() OVER(PARTITION BY category ORDER BY return_1y DESC NULLS LAST,code) AS category_rank
			FROM family_candidates
		)
		SELECT code FROM category_candidates WHERE category_rank<=$1 ORDER BY category,category_rank`, perCategory)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		result = append(result, code)
	}
	return result, rows.Err()
}
