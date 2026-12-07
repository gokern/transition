package transition_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/transition"
)

type state string

const (
	pending state = "pending"
	running state = "running"
	done    state = "done"
	failed  state = "failed"
)

var errNotActive = errors.New("account is not active")

func newTable() transition.Table[state] {
	return transition.New(map[state][]state{
		pending: {running, failed},
		running: {running, done, failed},
		done:    nil,
		failed:  {},
	})
}

func TestCheck(t *testing.T) {
	t.Parallel()

	table := newTable()

	require.NoError(t, table.Check(pending, running))
	require.NoError(t, table.Check(running, done))

	err := table.Check(pending, done)
	require.ErrorIs(t, err, transition.ErrForbidden)
	assert.Contains(t, err.Error(), `"pending"`)
	assert.Contains(t, err.Error(), `"done"`)

	var forbidden *transition.Error[state]

	require.ErrorAs(t, err, &forbidden)
	assert.Equal(t, pending, forbidden.From)
	assert.Equal(t, done, forbidden.To)
}

func TestCheckJoinedWithServiceSentinel(t *testing.T) {
	t.Parallel()

	err := errors.Join(errNotActive, newTable().Check(done, running))

	require.ErrorIs(t, err, errNotActive)
	require.ErrorIs(t, err, transition.ErrForbidden)
}

func TestSelfEdge(t *testing.T) {
	t.Parallel()

	table := newTable()

	assert.True(t, table.Allows(running, running), "a listed self-edge is allowed")
	require.NoError(t, table.Check(running, running))

	assert.False(t, table.Allows(pending, pending), "an unlisted self-edge is refused")
	require.ErrorIs(t, table.Check(pending, pending), transition.ErrForbidden)
}

func TestTerminal(t *testing.T) {
	t.Parallel()

	table := newTable()

	assert.True(t, table.Terminal(done))
	assert.True(t, table.Terminal(failed), "an empty list is terminal too")
	assert.False(t, table.Terminal(pending))
	assert.True(t, table.Terminal("unknown"), "an undeclared state is terminal: nothing leaves it")
	assert.Nil(t, table.Next(failed), "an empty list yields nil")

	for _, to := range []state{pending, running, done, failed} {
		require.ErrorIs(t, table.Check(done, to), transition.ErrForbidden)
		assert.Empty(t, table.Next(done))
	}
}

func TestUndeclaredStateIsRefused(t *testing.T) {
	t.Parallel()

	table := newTable()

	assert.False(t, table.Allows("unknown", running))
	assert.False(t, table.Allows(pending, "unknown"))
	require.ErrorIs(t, table.Check("unknown", "unknown"), transition.ErrForbidden)
	assert.Nil(t, table.Next("unknown"))
}

func TestZeroTableRefusesEverything(t *testing.T) {
	t.Parallel()

	var table transition.Table[state]

	require.ErrorIs(t, table.Check(pending, running), transition.ErrForbidden)
}

func TestNewRejectsUnknownTarget(t *testing.T) {
	t.Parallel()

	assert.PanicsWithValue(t,
		`transition: state "ghost" is the target of "pending" but is not declared`,
		func() {
			transition.New(map[state][]state{pending: {"ghost"}})
		})
}

func TestNewRejectsDuplicateTarget(t *testing.T) {
	t.Parallel()

	assert.PanicsWithValue(t,
		`transition: state "pending" lists "running" twice`,
		func() {
			transition.New(map[state][]state{pending: {running, running}, running: nil})
		})
}

func TestTableIsImmutable(t *testing.T) {
	t.Parallel()

	edges := map[state][]state{pending: {running}, running: nil}
	table := transition.New(edges)

	edges[pending][0] = pending
	edges[running] = []state{pending}
	table.Next(pending)[0] = done

	assert.True(t, table.Allows(pending, running))
	assert.False(t, table.Allows(pending, pending))
	assert.True(t, table.Terminal(running))
	assert.Equal(t, []state{running}, table.Next(pending))
}
