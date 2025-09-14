package bot

// SideEffectAction represents an operation that should be executed
// before the next dialog handler is invoked. It receives the current
// context (which may be a pointer) and can return an error.
type SideEffectAction func(ctx any) error

// StepResult holds the outcome of a dialog handler. Along with actions
// and updated context, a handler can request transition to another
// dialog and register side effects.
type StepResult[T any] struct {
        Actions     []Action
        Context     T
        Next        string
        SideEffects []SideEffectAction
}

// NextDialog sets the dialog name to be loaded after this step.
func (r StepResult[T]) NextDialog(name string) StepResult[T] {
        r.Next = name
        return r
}

// Dialog defines a dialog that operates with a typed context T.
// Each handler receives the current context value and returns the
// next step result.
type Dialog[T any] interface {
        OnText(Input, T) StepResult[T]
        OnStart(Input, T) StepResult[T]
        OnPhoto(Input, T) StepResult[T]
        OnVideo(Input, T) StepResult[T]
        OnVoice(Input, T) StepResult[T]
        OnPoll(Input, T) StepResult[T]
        OnCallback(Input, T) StepResult[T]
}

// AnyDialog is a dialog that works with untyped context. BotManager
// operates on this interface internally.
type AnyDialog interface {
        OnText(Input, any) StepResult[any]
        OnStart(Input, any) StepResult[any]
        OnPhoto(Input, any) StepResult[any]
        OnVideo(Input, any) StepResult[any]
        OnVoice(Input, any) StepResult[any]
        OnPoll(Input, any) StepResult[any]
        OnCallback(Input, any) StepResult[any]
}

// WrapDialog converts a typed Dialog into an AnyDialog used by the
// BotManager. It performs type assertions at runtime when invoking
// the underlying dialog.
func WrapDialog[T any](d Dialog[T]) AnyDialog {
        return dialogWrapper[T]{inner: d}
}

type dialogWrapper[T any] struct {
        inner Dialog[T]
}

func (w dialogWrapper[T]) OnText(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnText(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnStart(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnStart(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnPhoto(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnPhoto(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnVideo(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnVideo(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnVoice(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnVoice(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnPoll(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnPoll(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}

func (w dialogWrapper[T]) OnCallback(i Input, c any) StepResult[any] {
        ctx := c.(T)
        res := w.inner.OnCallback(i, ctx)
        return StepResult[any]{Actions: res.Actions, Context: res.Context, Next: res.Next, SideEffects: res.SideEffects}
}
