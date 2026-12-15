package touch_index

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/keystonedb/sdk-go/keystone"
	"github.com/keystonedb/sdk-go/test/requirements"
)

type TouchIndexEntity struct {
	keystone.BaseEntity
	RunID string `keystone:",indexed"`
	Note  string
}

type Requirement struct{}

func (*Requirement) Name() string { return "TouchIndex" }

func (*Requirement) Register(conn *keystone.Connection) error {
	conn.RegisterTypes(TouchIndexEntity{})
	return nil
}

func (*Requirement) Verify(actor *keystone.Actor, report requirements.Reporter) {
	report(requirements.NewResult("Only TouchIndex advances _last_update for an unindexed change", verify(actor)))
}

func verify(actor *keystone.Actor) error {
	ctx := context.Background()
	item := &TouchIndexEntity{RunID: uuid.NewString(), Note: "initial"}
	if err := actor.Mutate(ctx, item); err != nil {
		return err
	}
	// An aggregate reads the SQL index even when a simple query could use the primary store.
	lastUpdate := func() (time.Time, error) {
		resp, err := actor.Query(ctx, keystone.Type(TouchIndexEntity{}),
			keystone.WhereEquals("run_id", item.RunID), keystone.Max(keystone.PropertyLastUpdate, "updated"))
		if err != nil {
			return time.Time{}, err
		}
		if len(resp.Rows) != 1 || resp.Rows[0].Values["updated"].GetTime() == nil {
			return time.Time{}, fmt.Errorf("expected one index timestamp, got %v", resp.Rows)
		}
		return resp.Rows[0].Values["updated"].GetTime().AsTime(), nil
	}
	initial, err := lastUpdate()
	if err != nil {
		return err
	}
	time.Sleep(time.Second)
	item.Note = "ordinary update"
	if err := actor.Mutate(ctx, item, keystone.MutateProperties("note")); err != nil {
		return err
	}
	ordinary, err := lastUpdate()
	if err != nil {
		return err
	}
	item.Note = "TouchIndex update"
	if err := actor.Mutate(ctx, item, keystone.MutateProperties("note"), keystone.TouchIndex()); err != nil {
		return err
	}
	touched, err := lastUpdate()
	if err != nil {
		return err
	}
	if !ordinary.Equal(initial) || !touched.After(ordinary) {
		return fmt.Errorf("unexpected index timestamps: initial %v, ordinary %v, touched %v", initial, ordinary, touched)
	}
	return nil
}
