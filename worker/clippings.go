package worker

import (
	"context"
	"encoding/json"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/hibiken/asynq"
)

type UpdateClippingsOnNounDeletedPayload struct {
	Noun ent.Noun
}

func updateClippingsOnNounDeleted(ctx context.Context, t *asynq.Task) error {
	_, span := tracer.Start(ctx, "updateClippingsOnNounDeleted")
	defer span.End()

	var payload UpdateClippingsOnNounDeletedPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}
	noun := payload.Noun

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		return err
	}
	clippingStat := tx.Clipping.
		Query().
		Where(clipping.ContentContains(noun.Noun))

	count, err := clippingStat.Clone().Count(ctx)

	if err != nil {
		tx.Rollback()
		return err
	}

	if count == 0 {
		return tx.Commit()
	}

	cursor := 0
	step := 1000
	for cursor < count {
		clippings, err := clippingStat.
			Clone().
			Limit(step).
			Offset(cursor).
			All(ctx)

		if err != nil {
			tx.Rollback()
			return err
		}

		// delete noun from clippings that contain that noun
		// one by one
		for _, c := range clippings {
			newNounIds := make([]int, 0)
			for _, n := range c.Nouns {
				if n != noun.ID {
					newNounIds = append(newNounIds, n)
				}
			}
			err := tx.Clipping.UpdateOneID(c.ID).
				SetNouns(newNounIds).
				Exec(ctx)
			if err != nil {
				tx.Rollback()
				return err
			}
		}

		cursor += step
	}

	return tx.Commit()
}
