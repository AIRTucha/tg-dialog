# Telegram Dialog Framework

The project is a lightweight Go library for writing Telegram bots that follow
structured dialog flows. It focuses on a small but expressive API so you can
compose conversations step by step.

## Features

- **Typed dialogs** – define handlers with Go generics and keep your context
  strongly typed.
- **Bot manager** – routes updates, tracks user sessions and handles dialog
  transitions.
- **Action builders** – helpers to send text, buttons, polls, photos, voice,
  and other Telegram messages.
- **Side effects** – run custom logic before moving to the next dialog.
- **Pluggable session store** – ships with an in-memory store and allows
  custom implementations.

## Key Concepts

### BotManager
The `BotManager` wires a Telegram bot token, a session store and a set of
dialogs. It listens for updates and dispatches them to the current dialog for a
user. You typically create one instance in `main` and register your dialogs.

### Dialog
Dialogs are small state machines. Each dialog implements handlers like
`OnStart`, `OnText` or `OnPhoto`. Handlers receive a typed context value and
return a `StepResult` describing the next actions to take.

### StepResult and Actions
`StepResult` bundles outgoing actions, the next context value and optional
transitions to other dialogs. Actions are created with helpers such as
`NewTextAction`, `NewButtonAction` or `NewPhotoAction` and are executed by the
bot manager.

### Session Store
Session storage keeps track of the dialog and context for each user. The
library provides a simple in-memory implementation but the interface makes it
easy to plug in a persistent store for production bots.

## Quick Start

Add the module to your project and initialize the bot manager with your
dialogs. The snippet below greets the user and remembers a name for the current
session.

```go
package main

import (
    "os"

    "github.com/airtucha/tg-dialog.git/pkg/bot"
    "github.com/airtucha/tg-dialog.git/pkg/bot/session"
)

// helloDialog implements a simple two–step conversation.
// It does not keep any context, so we use an empty struct as the type.
type helloDialog struct{}

func (d helloDialog) OnStart(m bot.Input, _ struct{}) bot.StepResult[struct{}] {
    // Ask for the user's name; no state is stored yet so the context stays empty.
    return bot.StepResult[struct{}]{
        Actions: []bot.Action{bot.NewTextAction("What is your name?")},
        Context: struct{}{},
    }
}

func (d helloDialog) OnText(m bot.Input, _ struct{}) bot.StepResult[struct{}] {
    name := m.GetMessage()
    // Reply and end dialog – BotManager stores session state automatically.
    return bot.StepResult[struct{}]{
        Actions: []bot.Action{bot.NewTextAction("Nice to meet you, " + name + "!")},
        Context: struct{}{},
    }
}

func main() {
    // BotManager wires updates to dialogs and keeps session state in memory.
    mgr := bot.NewBotManagerService(
        bot.NewTgBotInstanceFactory(),
        session.NewLocalSessionStore[any](),
    )

    // Start dialog when bot receives `/start`.
    start := func(m bot.Input) []bot.Action {
        return []bot.Action{bot.NewStartDialogAction("hello", struct{}{})}
    }

    // Register dialogs by name; WrapDialog converts the typed dialog.
    dialogs := map[string]bot.AnyDialog{
        "hello": bot.WrapDialog[struct{}](helloDialog{}),
    }

    token := os.Getenv("TELEGRAM_TOKEN")
    // Begin polling Telegram for updates.
    if err := mgr.Listen(token, "example-bot", start, dialogs); err != nil {
        panic(err)
    }
}
```

`Action` helpers such as `NewButtonAction` and `NewTextAction` allow you to craft replies. To run the bot, compile the program and supply a valid Telegram bot token in the `TELEGRAM_TOKEN` environment variable. Real Telegram operation requires building with the `telebot` tag:

```
go build -tags telebot ./...
```

## Examples

### Button layouts

`NewButtonAction` accepts a `ButtonLayout` which defines rows of buttons. Helper builders simplify common layouts:

```go
actions := []bot.Action{
    bot.NewButtonAction(
        // NewSingleRowLayout places buttons horizontally in one row.
        bot.NewSingleRowLayout("Yes", "No"),
        "Do you agree?",
    ),
}
```

You can also create grids of buttons using `NewGridLayout`. The following renders two rows with two buttons each:

```go
bot.NewButtonAction(
    // NewGridLayout(2, ...) arranges buttons in two columns.
    bot.NewGridLayout(2, "One", "Two", "Three", "Four"),
    "Pick a number:",
)
```

### Multi‑step dialog with buttons

Below is a dialog that stores intermediate state and uses buttons at each step. The user first selects a color, then confirms the choice:

```go
type colorDialog struct{}

func (colorDialog) OnStart(_ bot.Input, _ string) bot.StepResult[string] {
    // Initial step: present color options and keep empty context until one is chosen.
    return bot.StepResult[string]{
        Actions: []bot.Action{
            bot.NewButtonAction(bot.NewGridLayout(3, "Red", "Green", "Blue"), "Pick a color:"),
        },
        Context: "",
    }
}

func (colorDialog) OnText(m bot.Input, ctx string) bot.StepResult[string] {
    if ctx == "" {
        // No color saved yet: store the selection and ask for confirmation.
        color := m.GetMessage()
        return bot.StepResult[string]{
            Actions: []bot.Action{
                bot.NewButtonAction(bot.NewSingleRowLayout("Yes", "No"), "Use "+color+"?"),
            },
            Context: color,
        }
    }

    if m.GetMessage() == "Yes" {
        // User confirmed the color choice.
        return bot.StepResult[string]{
            Actions: []bot.Action{bot.NewTextAction("Great choice!")},
            Context: "",
        }
    }
    // Any answer other than Yes cancels the operation.
    return bot.StepResult[string]{
        Actions: []bot.Action{bot.NewTextAction("Okay, cancelled.")},
        Context: "",
    }
}
```

Integrate the dialog with the manager just like the earlier example by wrapping it with `bot.WrapDialog` and adding it to the `dialogs` map, then start it with `NewStartDialogAction`.

### Echoing received photos

Dialogs can also react to incoming media. The next snippet echoes back any photo the user sends:

```go
type photoEchoDialog struct{}

func (photoEchoDialog) OnPhoto(m bot.Input, _ struct{}) bot.StepResult[struct{}] {
    // Echo the incoming photo back to the user.
    return bot.StepResult[struct{}]{
        Actions: []bot.Action{bot.NewPhotoAction(m.GetPhoto())},
        Context: struct{}{},
    }
}
```

### Sending media and polls

You can mix different message types in the actions slice. Here the dialog sends a photo followed by a poll:

```go
func (mediaDialog) OnStart(_ bot.Input, _ struct{}) bot.StepResult[struct{}] {
    actions := []bot.Action{
        bot.NewPhotoAction("existing-file-id"), // reuse a previously uploaded photo
        bot.NewPollAction("Favorite color?", []string{"Red", "Green", "Blue"}), // follow with a poll
    }
    return bot.StepResult[struct{}]{Actions: actions, Context: struct{}{},}
}
```

## Side effects and dialog handoff

Handlers may perform side effects before handing control to another dialog. A `NextDialog` name triggers the target dialog's `OnStart` handler after side effects run.

```go
type firstDialog struct{}

func (firstDialog) OnStart(m bot.Input, _ struct{}) bot.StepResult[struct{}] {
    return bot.StepResult[struct{}]{
        Actions: []bot.Action{bot.NewTextAction("Logging and handing off...")},
        Context: struct{}{},
        SideEffects: []bot.SideEffectAction{
            // This function runs before transitioning to the next dialog.
            func(ctx any) error {
                log.Println("side effect for", m.GetUserId())
                return nil
            },
        },
        NextDialog: "second", // move to secondDialog after the side effect
    }
}

type secondDialog struct{}

func (secondDialog) OnStart(m bot.Input, _ struct{}) bot.StepResult[struct{}] {
    return bot.StepResult[struct{}]{
        Actions: []bot.Action{bot.NewTextAction("Welcome to the next dialog")}, // greet after handoff
        Context: struct{}{},
    }
}
```

When `firstDialog` runs, the log side effect executes and then control moves to `secondDialog`, whose `OnStart` handler sends the follow-up message.

## Confirmation sub-dialog

One dialog can call another and later resume based on its response. The example below captures an item, hands off to a
confirmation dialog and then returns to the original flow:

```go
type checkoutDialog struct{}

func (checkoutDialog) OnStart(_ bot.Input, _ string) bot.StepResult[string] {
    // First step asks for the item to purchase.
    return bot.StepResult[string]{
        Actions: []bot.Action{bot.NewTextAction("What item would you like to buy?")},
        Context: "",
    }
}

func (checkoutDialog) OnText(m bot.Input, _ string) bot.StepResult[string] {
    item := m.GetMessage()
    // Store the item name and hand off to the confirmation dialog.
    return bot.StepResult[string]{Context: item}.NextDialog("confirm")
}

type confirmDialog struct{}

func (confirmDialog) OnStart(_ bot.Input, item string) bot.StepResult[string] {
    return bot.StepResult[string]{
        Actions: []bot.Action{
            bot.NewButtonAction(bot.NewSingleRowLayout("Yes", "No"), "Order "+item+"?"),
        },
        Context: item, // keep item so we can resume checkout with the same value
    }
}

func (confirmDialog) OnText(m bot.Input, item string) bot.StepResult[string] {
    if m.GetMessage() == "Yes" {
        actions := []bot.Action{bot.NewTextAction("Order placed for "+item)}
        // Send confirmation and resume the original checkout dialog.
        return bot.StepResult[string]{Actions: actions}.NextDialog("checkout")
    }
    actions := []bot.Action{bot.NewTextAction("Cancelled.")}
    // On any other response, cancel and return to checkout.
    return bot.StepResult[string]{Actions: actions}.NextDialog("checkout")
}
```

This flow shows a multi-stage dialog that calls a confirmation sub-dialog and then returns to the original `checkout` dialog.

## Custom session store

To persist sessions, implement the `session.SessionStore` interface. The example below keeps data in a map guarded by a mutex:

```go
// memoryStore is a threadsafe map-based implementation of SessionStore.
type memoryStore[T any] struct {
    mu    sync.Mutex                         // guards the session map
    data  map[string]*session.Session[T]     // in-memory storage
}

func newMemoryStore[T any]() *memoryStore[T] {
    // allocate the map on creation
    return &memoryStore[T]{data: make(map[string]*session.Session[T])}
}

func (s *memoryStore[T]) Get(tok string) (*session.Session[T], exceptions.BotError) {
    s.mu.Lock()
    defer s.mu.Unlock()
    return s.data[tok], nil // look up session by token
}

func (s *memoryStore[T]) Set(tok string, val *session.Session[T]) exceptions.BotError {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.data[tok] = val // store session
    return nil
}

func (s *memoryStore[T]) Delete(tok string) exceptions.BotError {
    s.mu.Lock()
    defer s.mu.Unlock()
    delete(s.data, tok) // remove session
    return nil
}
```

Construct the bot manager with `newMemoryStore` instead of the default in-memory store to plug in your own persistence layer.

## Development
Run tests with:

```sh
go test ./...
```
