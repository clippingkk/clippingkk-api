package schema

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/sirupsen/logrus"
)

type nounScope string

const (
	NounScopeAll      nounScope = "all"
	NounScopeBook     nounScope = "book"
	NounScopeClipping nounScope = "clipping"
	NounScopeForbid   nounScope = "forbid"
)

var nounScopeMapping = map[int]nounScope{
	0: NounScopeAll,
	1: NounScopeBook,
	2: NounScopeClipping,
	3: NounScopeForbid,
}

func (n nounScope) Int() int {
	for k, v := range nounScopeMapping {
		if v == n {
			return k
		}
	}
	return 0
}

type nounInput struct {
	Payload struct {
		Noun       string
		BookID     *string
		ClippingID *int32
		Content    string
		Scope      nounScope
	}
}

type nounUpdateArgs struct {
	ID      int32
	Payload struct {
		Content string
		Scope   nounScope
	}
}

type nounArgs struct {
	ID int32
}

func (QueryResolver) Noun(ctx context.Context, args nounArgs) (resp nounResponse, err error) {
	nn, err := model.EntClient.Noun.Get(ctx, int(args.ID))
	if err != nil {
		return
	}
	resp.data = *nn
	return
}

func (QueryResolver) CreateNoun(ctx context.Context, args nounInput) (nounResponse, error) {
	userID := ctx.Value("userId").(int)
	payload := args.Payload

	scopeInt := payload.Scope.Int()
	var clippingId int

	if payload.ClippingID != nil {
		clippingId = int(*payload.ClippingID)
	}

	tx, err := model.EntClient.Tx(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return nounResponse{}, err
	}

	nn, err := tx.Noun.Create().
		SetNoun(payload.Noun).
		SetNillableBookID(payload.BookID).
		SetNillableClippingID(&clippingId).
		SetContent(payload.Content).
		SetScope(scopeInt).
		SetCreatorID(userID).
		SetUpdaters([]int{userID}).
		Save(ctx)
	if err != nil {
		tx.Rollback()
		return nounResponse{}, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	// update all clippings with the new noun
	err = tx.
		Clipping.
		Update().
		Where(clipping.ContentContains(payload.Noun)).
		AppendNouns([]int{nn.ID}).
		Exec(ctx)
	if err != nil {
		tx.Rollback()
		return nounResponse{}, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	err = tx.Commit()
	return nounResponse{
		data: *nn,
	}, err
}

func (QueryResolver) UpdateNoun(ctx context.Context, args nounUpdateArgs) (nounResponse, error) {
	userID := ctx.Value("userId").(int)
	me, err := model.EntClient.User.Get(ctx, userID)

	if err != nil {
		return nounResponse{}, err
	}

	if !isUserPremium(me) {
		return nounResponse{}, NewGraphQLHttpError(http.StatusPaymentRequired, errors.New("premium account required"))
	}

	if args.Payload.Scope == NounScopeForbid {
		if !isAdmin(ctx) {
			return nounResponse{}, NewGraphQLHttpError(http.StatusForbidden, errors.New("forbidden. only admin can do that"))
		}
	}

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		return nounResponse{}, err
	}

	prevNoun, err := tx.Noun.Get(ctx, int(args.ID))
	if err != nil {
		tx.Rollback()
		return nounResponse{}, err
	}

	stat := tx.Noun.UpdateOneID(int(args.ID)).
		SetContent(args.Payload.Content).
		SetScope(args.Payload.Scope.Int())

	alreadyExistsInUpdaters := false
	for _, v := range prevNoun.Updaters {
		if v == userID {
			alreadyExistsInUpdaters = true
		}
	}
	if !alreadyExistsInUpdaters {
		stat = stat.SetUpdaters(append(prevNoun.Updaters, userID))
	}

	nn, err := stat.Save(ctx)
	if err != nil {
		tx.Rollback()
		return nounResponse{}, err
	}
	err = tx.Commit()

	// TODO:
	// update all clippings with the new noun content if scope changed

	return nounResponse{
		data: *nn,
	}, err
}

func (QueryResolver) DeleteNoun(ctx context.Context, args struct {
	ID int32
}) (bool, error) {
	if !isAdmin(ctx) {
		return false, NewGraphQLHttpError(http.StatusForbidden, errors.New("forbidden. only admin can do that"))
	}

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		return false, err
	}

	noun, err := tx.Noun.Get(ctx, int(args.ID))
	if err != nil {
		tx.Rollback()
		return false, err
	}

	taskReq, err := worker.
		NewTaskUpdateClippingsOnNounDeleted(
			worker.UpdateClippingsOnNounDeletedPayload{
				Noun: *noun,
			},
		)

	if err != nil {
		tx.Rollback()
		return false, err
	}

	jb, err := worker.WorkerProducer.EnqueueContext(ctx, taskReq)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return false, err
	}

	logrus.Infoln("enqueue update clippings job: ", jb.ID)

	err = tx.Noun.DeleteOneID(int(args.ID)).Exec(ctx)
	if err != nil {
		tx.Rollback()
		return false, err
	}

	err = tx.Commit()
	return true, err
}

type nounResponse struct {
	data ent.Noun
}

func (n nounResponse) ID() int32 {
	return int32(n.data.ID)
}
func (n nounResponse) Noun() string {
	return n.data.Noun
}
func (n nounResponse) BookID() *string {
	if n.data.BookID == "" {
		return nil
	}
	return &n.data.BookID
}
func (n nounResponse) Clipping(ctx context.Context) (*clippingResponse, error) {
	if n.data.ClippingID < 0 {
		return nil, nil
	}

	clipping, err := model.EntClient.Clipping.Get(ctx, n.data.ClippingID)

	if err != nil {
		return nil, err
	}
	result := &model.Clipping{}
	result.From(clipping)
	return &clippingResponse{
		Clipping: *result,
		Limit:    5,
		LastID:   1 << 30,
	}, nil
}
func (n nounResponse) Content() string {
	return n.data.Content
}
func (n nounResponse) Updaters(ctx context.Context) (result []userResponse, err error) {
	us, err := model.
		EntClient.
		User.
		Query().
		Where(user.IDIn(n.data.Updaters...)).
		All(ctx)

	if err != nil {
		return
	}

	requester := ctx.Value("userId").(int)
	for _, u := range us {
		uu := &model.User{}
		uu.FromEnt(u)
		result = append(result, userResponse{
			user:          *uu,
			requestUserID: requester,
			recentsPagination: pagination{
				Limit: 1,
			},
		})
	}

	return
}
func (n nounResponse) Scope() nounScope {
	val, ok := nounScopeMapping[n.data.Scope]
	if !ok {
		return NounScopeAll
	}
	return val
}
func (n nounResponse) Creator(ctx context.Context) (result userResponse, err error) {
	uu := &model.User{}

	// model.EntClient.User.Get(ctx, n.data.QueryCreator(), uu)
	u, err := n.data.QueryCreator().Only(ctx)

	if err != nil {
		return
	}
	uu.FromEnt(u)
	result = userResponse{
		user:          *uu,
		requestUserID: ctx.Value("userId").(int),
	}
	return
}
func (n nounResponse) CreatedAt() string {
	return n.data.CreateTime.Format(time.RFC3339)
}
func (n nounResponse) UpdatedAt() string {
	return n.data.UpdateTime.Format(time.RFC3339)
}
