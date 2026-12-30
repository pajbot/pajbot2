package report

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/pajbot/pajbot2/pkg"
	"github.com/pajbot/pajbot2/pkg/pubsub"
)

type testChannel struct {
	id   string
	name string
}

func (c testChannel) GetID() string   { return c.id }
func (c testChannel) GetName() string { return c.name }

type testChannelStore struct {
	channels map[string]pkg.Channel
}

func (s *testChannelStore) TwitchChannel(channelID string) pkg.Channel {
	return s.channels[channelID]
}

func (s *testChannelStore) RegisterTwitchChannel(channel pkg.Channel) {
	s.channels[channel.GetID()] = channel
}

type testUser struct {
	id    string
	name  string
	perms map[string]pkg.Permission
}

func (u *testUser) HasPermission(ch pkg.Channel, p pkg.Permission) bool {
	return u.perms[ch.GetID()]&p != 0
}
func (u *testUser) HasGlobalPermission(pkg.Permission) bool { return false }
func (u *testUser) HasChannelPermission(ch pkg.Channel, p pkg.Permission) bool {
	return u.HasPermission(ch, p)
}
func (u *testUser) GetName() string        { return u.name }
func (u *testUser) GetDisplayName() string { return u.name }
func (u *testUser) GetID() string          { return u.id }
func (u *testUser) IsModerator() bool      { return false }
func (u *testUser) IsBroadcaster() bool    { return false }
func (u *testUser) IsVIP() bool            { return false }
func (u *testUser) IsSubscriber() bool     { return false }
func (u *testUser) GetBadges() map[string]int {
	return nil
}
func (u *testUser) SetID(string) error   { return nil }
func (u *testUser) SetName(string) error { return nil }

type testClient struct {
	user     pkg.User
	received chan Report
}

func (c *testClient) IsApplication() bool              { return false }
func (c *testClient) Connection() pkg.PubSubConnection { return c }
func (c *testClient) AuthenticatedUser() pkg.User      { return c.user }
func (c *testClient) MessageReceived(_ pkg.PubSubSource, topic string, data []byte) error {
	if topic != "ReportReceived" {
		return nil
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}
	c.received <- r
	return nil
}

func TestReportReceivedScopedToSubscribedChannel(t *testing.T) {
	ps := pubsub.New()
	go ps.Run()

	channelA := testChannel{id: "chan-a", name: "channel_a"}
	channelB := testChannel{id: "chan-b", name: "channel_b"}

	holder := &Holder{
		pubSub: ps,
		channelStore: &testChannelStore{
			channels: map[string]pkg.Channel{
				channelA.id: channelA,
				channelB.id: channelB,
			},
		},
		reportsMutex: &sync.Mutex{},
		reports:      make(map[uint32]Report),
	}
	ps.HandleSubscribe(holder, "ReportReceived")

	// User X only has moderation permission in channel B, not channel A.
	clientB := &testClient{
		user: &testUser{
			id:   "user-x",
			name: "user_x",
			perms: map[string]pkg.Permission{
				channelB.id: pkg.PermissionModeration,
			},
		},
		received: make(chan Report, 4),
	}

	// User M has moderation permission in channel A.
	clientA := &testClient{
		user: &testUser{
			id:   "user-m",
			name: "user_m",
			perms: map[string]pkg.Permission{
				channelA.id: pkg.PermissionModeration,
			},
		},
		received: make(chan Report, 4),
	}

	ps.Subscribe(clientB, "ReportReceived", json.RawMessage(`{"ChannelID":"chan-b"}`))
	ps.Subscribe(clientA, "ReportReceived", json.RawMessage(`{"ChannelID":"chan-a"}`))
	// User X attempting to subscribe to channel A must be rejected.
	ps.Subscribe(clientB, "ReportReceived", json.RawMessage(`{"ChannelID":"chan-a"}`))

	reportA := Report{
		ID:       42,
		Channel:  ReportUser{ID: channelA.id, Name: channelA.name, Type: "twitch"},
		Reporter: ReportUser{ID: "user-y", Name: "user_y"},
		Target:   ReportUser{ID: "user-z", Name: "user_z"},
		Reason:   "spam",
	}

	ps.Publish(holder, "ReportReceived", reportA)

	select {
	case got := <-clientA.received:
		if got.ID != reportA.ID || got.Channel.ID != channelA.id {
			t.Fatalf("clientA received unexpected report: %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for clientA to receive channel A report")
	}

	select {
	case leaked := <-clientB.received:
		t.Fatalf("clientB (subscribed to chan-b) should not receive report from chan-a, got: %+v", leaked)
	case <-time.After(200 * time.Millisecond):
		// Expected: no report leaked to channel B subscriber.
	}
}
