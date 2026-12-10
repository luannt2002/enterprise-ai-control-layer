package pgstore

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var transientCodes = map[string]bool{"55P03": true, "25006": true, "25P03": true, "25P04": true}

func classifyPGError(err error) error {
	var scanErr pgx.ScanArgError
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, pgx.ErrTxCommitRollback) || errors.As(err, &scanErr) {
		return contracts.Label(contracts.FaultCode, err)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return contracts.Label(contracts.Infra("postgres"), err)
	}
	class := pgErr.Code
	if len(class) >= 2 {
		class = class[:2]
	}
	switch {
	case class == "08" || class == "40" || class == "53" || class == "57" || class == "58" || transientCodes[pgErr.Code]:
		return contracts.Label(contracts.Infra("postgres"), err)
	case class == "22" || class == "23":
		return contracts.Label(contracts.FaultData, err)
	default:
		return contracts.Label(contracts.FaultCode, err)
	}
}

func SQLState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}
