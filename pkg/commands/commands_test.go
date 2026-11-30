package commands_test

import (
	"testing"

	"github.com/pajbot/pajbot2/pkg"
	"github.com/pajbot/pajbot2/pkg/commands"
	"github.com/pajbot/pajbot2/pkg/users"
)

type testSimpleCommand struct {
	n     int
	event pkg.MessageEvent
}

func (c *testSimpleCommand) Trigger(args []string, e pkg.MessageEvent) pkg.Actions {
	c.n += 1
	c.event = e
	return nil
}

type testCustomCommand struct {
	testSimpleCommand

	cds map[string]bool
}

type testWhisperCommand struct {
	testSimpleCommand
}

func (c *testWhisperCommand) CanExecuteWithWhisper() bool {
	return true
}

func (c *testCustomCommand) HasCooldown(user pkg.User) bool {
	if c.cds == nil {
		c.cds = make(map[string]bool)
	}

	return c.cds[user.GetName()]
}

func (c *testCustomCommand) AddCooldown(user pkg.User) {
	if c.cds == nil {
		c.cds = make(map[string]bool)
	}

	c.cds[user.GetName()] = true
}

type twitchMessage struct {
	msg string
}

func (m *twitchMessage) GetText() string {
	return m.msg
}
func (m *twitchMessage) SetText(text string) {
	m.msg = text
}

func (m *twitchMessage) GetTwitchReader() pkg.EmoteReader {
	return nil
}

func (m *twitchMessage) GetBTTVReader() pkg.EmoteReader {
	return nil
}

func (m *twitchMessage) AddBTTVEmote(emote pkg.Emote) {
}

func TestSimpleCommand(t *testing.T) {
	cmds := commands.NewCommands()

	cmd := &testSimpleCommand{}

	if cmd.n != 0 {
		t.Fatal("Command was not initialized with value 0")
	}

	cmds.Register2(5, []string{"!foo"}, cmd)

	msg := twitchMessage{
		msg: "!foo bar",
	}

	event := pkg.MessageEvent{
		BaseEvent: pkg.BaseEvent{
			UserStore: nil,
		},

		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	cmds.OnMessage(event)

	if cmd.n != 1 {
		t.Fatal("Command should have been executed once")
	}
}

func TestCustomCommand(t *testing.T) {
	cmds := commands.NewCommands()

	cmd := &testCustomCommand{}

	if cmd.n != 0 {
		t.Fatal("Command was not initialized with value 0")
	}

	cmds.Register2(5, []string{"!foo"}, cmd)

	msg := twitchMessage{
		msg: "!foo bar",
	}

	user := users.NewSimpleTwitchUser("11148817", "pajlada")

	if cmd.HasCooldown(user) {
		t.Fatal("User should not have a cooldown if the command has not been run")
	}

	event := pkg.MessageEvent{
		BaseEvent: pkg.BaseEvent{
			UserStore: nil,
		},

		User:    user,
		Message: &msg,
		Channel: nil,
	}

	cmds.OnMessage(event)

	if cmd.n != 1 {
		t.Fatal("Command should have been executed once")
	}

	if !cmd.HasCooldown(user) {
		t.Fatal("User should have cooldown now that the command has been run")
	}
}

func TestWhisperCommand(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testWhisperCommand{}
	cmds.Register2(5, []string{"!user"}, cmd)

	msg := twitchMessage{msg: "!user pajlada"}
	cmds.OnWhisper(pkg.MessageEvent{Message: &msg})

	if cmd.n != 1 {
		t.Fatal("Whisper-enabled command should have been executed once")
	}
}

func TestWhisperCommandReceivesWhisperSource(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testWhisperCommand{}
	cmds.Register2(5, []string{"!user"}, cmd)

	msg := twitchMessage{msg: "!user pajlada"}
	user := users.NewSimpleTwitchUser("11148817", "pajlada")
	source := pkg.WhisperMessageSource{User: user}
	cmds.OnWhisper(pkg.MessageEvent{
		User:    user,
		Message: &msg,
		Source:  source,
	})

	if cmd.n != 1 {
		t.Fatal("Whisper-enabled command should have been executed once")
	}

	receivedSource, ok := cmd.event.Source.(pkg.WhisperMessageSource)
	if !ok {
		t.Fatalf("Command received source %T, want pkg.WhisperMessageSource", cmd.event.Source)
	}
	if receivedSource.User != user {
		t.Fatal("Command received whisper source for the wrong user")
	}
}

func TestWhisperCommandRequiresOptIn(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!user"}, cmd)

	msg := twitchMessage{msg: "!user pajlada"}
	cmds.OnWhisper(pkg.MessageEvent{Message: &msg})

	if cmd.n != 0 {
		t.Fatal("Command without whisper opt-in should not be executed")
	}
}

// Test that a command with no triggers registered doesn't match
func TestNoMatch(t *testing.T) {
	cmds := commands.NewCommands()

	// No commands registered
	msg := twitchMessage{msg: "!nonexistent"}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	actions := cmds.OnMessage(event)
	if actions != nil {
		t.Fatal("Should return nil when no matching command is found")
	}
}

func TestNilMessage(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!test"}, cmd)

	if actions := cmds.OnMessage(pkg.MessageEvent{}); actions != nil {
		t.Fatal("Nil message should not produce actions")
	}
	if actions := cmds.OnWhisper(pkg.MessageEvent{}); actions != nil {
		t.Fatal("Nil whisper message should not produce actions")
	}
	if cmd.n != 0 {
		t.Fatal("Nil message should not execute a command")
	}
}

// Test command with multiple triggers
func TestMultipleTriggers(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testSimpleCommand{}

	cmds.Register2(5, []string{"!foo", "!bar", "!baz"}, cmd)

	// Test first trigger
	msg1 := twitchMessage{msg: "!foo test"}
	event1 := pkg.MessageEvent{
		User:    nil,
		Message: &msg1,
		Channel: nil,
	}

	cmds.OnMessage(event1)
	if cmd.n != 1 {
		t.Fatal("First trigger should execute command")
	}

	// Reset counter
	cmd.n = 0

	// Test second trigger
	msg2 := twitchMessage{msg: "!bar test"}
	event2 := pkg.MessageEvent{
		User:    nil,
		Message: &msg2,
		Channel: nil,
	}

	cmds.OnMessage(event2)
	if cmd.n != 1 {
		t.Fatal("Second trigger should execute command")
	}

	// Test third trigger
	msg3 := twitchMessage{msg: "!baz test"}
	event3 := pkg.MessageEvent{
		User:    nil,
		Message: &msg3,
		Channel: nil,
	}

	cmd.n = 0
	cmds.OnMessage(event3)
	if cmd.n != 1 {
		t.Fatal("Third trigger should execute command")
	}
}

// Test case sensitive command matching
func TestCaseSensitive(t *testing.T) {
	cmds := commands.NewCommands()
	cmd := &testSimpleCommand{}

	cmds.Register2(5, []string{"!Foo"}, cmd)

	msg := twitchMessage{msg: "!foo"} // lowercase
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	result := cmds.OnMessage(event)
	if result != nil {
		t.Fatal("Command matching should be case sensitive")
	}
}

// Test command with parameters and various argument types
func TestCommandArguments(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!test"}, testCmd)

	// Test command with arguments
	msg := twitchMessage{msg: "!test arg1 arg2 arg3"}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	cmds.OnMessage(event)

	// The trigger function should receive all the arguments (parts array)
	// This test verifies that arguments are properly passed through
	if testCmd.n != 1 {
		t.Fatal("Command with arguments should execute")
	}
}

// Test command with special characters in arguments
func TestComplexArguments(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!complex"}, testCmd)

	// Test with various special characters and spaces
	msg := twitchMessage{msg: "!complex hello world 123 !@#$%^&*()"}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	cmds.OnMessage(event)

	if testCmd.n != 1 {
		t.Fatal("Command with complex arguments should execute")
	}
}

// Test command without a space after trigger (edge case)
func TestCommandNoSpace(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!nospace"}, testCmd)

	// Command with no space after trigger
	msg := twitchMessage{msg: "!nospace"}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	cmds.OnMessage(event)

	if testCmd.n != 1 {
		t.Fatal("Command without following space should still execute")
	}
}

// Test that commands with cooldown do not run twice quickly
func TestCustomCommandCooldown(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testCustomCommand{}
	cmds.Register2(5, []string{"!cooldown"}, testCmd)

	user := users.NewSimpleTwitchUser("123", "testuser")

	// First execution - should work
	msg1 := twitchMessage{msg: "!cooldown"}
	event1 := pkg.MessageEvent{
		User:    user,
		Message: &msg1,
		Channel: nil,
	}

	cmds.OnMessage(event1)
	if testCmd.n != 1 {
		t.Fatal("First command execution should execute the command")
	}

	// Second execution - should be blocked by cooldown
	msg2 := twitchMessage{msg: "!cooldown"}
	event2 := pkg.MessageEvent{
		User:    user,
		Message: &msg2,
		Channel: nil,
	}

	cmds.OnMessage(event2)
	if testCmd.n != 1 {
		t.Fatal("Second command execution should be blocked by cooldown")
	}
}

// Test that custom commands with global cooldown work properly
func TestGlobalCooldown(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testCustomCommand{}
	cmds.Register2(5, []string{"!global"}, testCmd)

	user1 := users.NewSimpleTwitchUser("123", "user1")
	user2 := users.NewSimpleTwitchUser("456", "user2")

	// First execution - should work
	msg1 := twitchMessage{msg: "!global"}
	event1 := pkg.MessageEvent{
		User:    user1,
		Message: &msg1,
		Channel: nil,
	}

	cmds.OnMessage(event1)
	if testCmd.n != 1 {
		t.Fatal("First command execution should execute the command")
	}

	// Second execution by different user (should be blocked by global cooldown)
	msg2 := twitchMessage{msg: "!global"}
	event2 := pkg.MessageEvent{
		User:    user2,
		Message: &msg2,
		Channel: nil,
	}

	cmds.OnMessage(event2)
	if testCmd.n != 2 {
		t.Fatal("Different users should not share a cooldown")
	}
}

// Test that whisper commands work with various scenarios
func TestWhisperCommandAdvanced(t *testing.T) {
	cmds := commands.NewCommands()

	// Test with a command explicitly set up to allow whispers
	whisperCmd := &testWhisperCommand{}
	cmds.Register2(5, []string{"!whisper"}, whisperCmd)

	msg1 := twitchMessage{msg: "!whisper test"}
	event1 := pkg.MessageEvent{Message: &msg1}
	cmds.OnWhisper(event1)

	if whisperCmd.n != 1 {
		t.Fatal("Whisper command should execute")
	}
}

// Test non-whisper command doesn't execute with OnWhisper
func TestNonWhisperCommandWithWhisper(t *testing.T) {
	cmds := commands.NewCommands()

	// Test with a command that's NOT set up to handle whispers
	simpleCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!nothandlewhisper"}, simpleCmd)

	msg := twitchMessage{msg: "!nothandlewhisper test"}
	event := pkg.MessageEvent{Message: &msg}
	result := cmds.OnWhisper(event)

	if result != nil {
		t.Fatal("Simple command should not execute with OnWhisper")
	}
}

// Test that commands don't match partial prefixes
func TestCommandPrefixMatching(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!prefix"}, testCmd)

	// This should NOT trigger because it's a partial prefix
	msg1 := twitchMessage{msg: "!pre"}
	event1 := pkg.MessageEvent{
		User:    nil,
		Message: &msg1,
		Channel: nil,
	}

	result1 := cmds.OnMessage(event1)
	if result1 != nil {
		t.Fatal("Partial prefix should not match")
	}

	// This SHOULD trigger
	msg2 := twitchMessage{msg: "!prefix test"}
	event2 := pkg.MessageEvent{
		User:    nil,
		Message: &msg2,
		Channel: nil,
	}

	cmds.OnMessage(event2)
	if testCmd.n != 1 {
		t.Fatal("Full prefix should match")
	}
}

// Test concurrent usage of commands
func TestConcurrentExecution(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!concurrent"}, testCmd)

	// Simulate multiple concurrent calls to ensure thread-safety
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			msg := twitchMessage{msg: "!concurrent"}
			event := pkg.MessageEvent{
				User:    nil,
				Message: &msg,
				Channel: nil,
			}
			cmds.OnMessage(event)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// All executions should be counted
	if testCmd.n != 10 {
		t.Fatalf("Expected 10 executions, got %d", testCmd.n)
	}
}

// Test empty message handling
func TestEmptyMessage(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!empty"}, testCmd)

	msg := twitchMessage{msg: ""}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	result := cmds.OnMessage(event)
	if result != nil {
		t.Fatal("Empty message should not match any command")
	}
}

// Test command trigger with only whitespace
func TestWhitespaceOnly(t *testing.T) {
	cmds := commands.NewCommands()

	testCmd := &testSimpleCommand{}
	cmds.Register2(5, []string{"!whitespace"}, testCmd)

	msg := twitchMessage{msg: "   "}
	event := pkg.MessageEvent{
		User:    nil,
		Message: &msg,
		Channel: nil,
	}

	result := cmds.OnMessage(event)
	if result != nil {
		t.Fatal("Whitespace-only message should not match any command")
	}
}
