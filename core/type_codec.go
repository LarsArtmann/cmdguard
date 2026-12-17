package core

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
	"sync"

	"github.com/spf13/pflag"
)

// TypeCodec defines how a flag type is registered, parsed, defaulted, and set.
type TypeCodec interface {
	Register(flags *pflag.FlagSet, tag FlagTag) error
	Parse(value string, tag FlagTag) (any, error)
	Default(tag FlagTag) any
}

// registerStringFlag registers a string flag with optional shorthand.
func registerStringFlag(flags *pflag.FlagSet, name, short, value, usage string) {
	if short != "" {
		_ = flags.StringP(name, short, value, usage)
	} else {
		_ = flags.String(name, value, usage)
	}
}

// registerStringFlagFromTag registers a string flag from a FlagTag's name,
// shorthand, default, and help. The help text is used as given:
// dispatchRegister has already completed it with the accepted values, so no
// handler adds the list itself.
func registerStringFlagFromTag(flags *pflag.FlagSet, tag FlagTag) error {
	registerStringFlag(flags, tag.Name, tag.Short, tag.Default, tag.Help)

	return nil
}

// helpWithValues returns help followed by the accepted values as an
// "(one of: a, b)" suffix, so the list a value is validated against is
// readable in --help. It is the single place that formats the suffix; every
// flag kind that validates against a value list must render its help through
// it. Help that already carries the exact suffix is returned unchanged, and
// without values the help is returned as is.
func helpWithValues(help string, values []string) string {
	if len(values) == 0 {
		return help
	}

	suffix := " (one of: " + strings.Join(values, ", ") + ")"
	if strings.Contains(help, suffix) {
		return help
	}

	return help + suffix
}

// listedValues returns the values a flag's help text lists: the `values`
// tag or, for the log level and log format types, the built-in list their
// parse step enforces when the tag names none. nil when the flag has no list.
func listedValues(tag FlagTag) []string {
	if len(tag.Values) > 0 {
		return tag.Values
	}

	switch tag.Type {
	case reflect.TypeFor[LogLevel]():
		return logLevelAllowed
	case reflect.TypeFor[LogFormat]():
		return logFormatAllowed
	default:
		return nil
	}
}

// tagHelpWithValues returns tag's help text followed by the values the flag
// accepts. Flag registration and [FlagRegistry.GenerateHelp] both render a
// flag's usage through it, so --help, the describe contract's usage, and the
// generated help cannot drift.
func tagHelpWithValues(tag FlagTag) string {
	return helpWithValues(tag.Help, listedValues(tag))
}

// TypeCodecFunc is a functional adapter for TypeCodec. A nil RegisterFunc
// is tolerated at the adapter level (for derived/internal handlers) but is
// rejected by dispatchRegister: a handler that registers nothing makes the
// flag silently vanish, surfacing later as "unknown flag" at invocation time.
type TypeCodecFunc struct {
	ParseFunc    func(value string, tag FlagTag) (any, error)
	DefaultFunc  func(tag FlagTag) any
	RegisterFunc func(flags *pflag.FlagSet, tag FlagTag) error
}

func (h TypeCodecFunc) Register(flags *pflag.FlagSet, tag FlagTag) error {
	if h.RegisterFunc != nil {
		return h.RegisterFunc(flags, tag)
	}

	return nil
}

func (h TypeCodecFunc) Parse(value string, tag FlagTag) (any, error) {
	if h.ParseFunc == nil {
		return nil, fmt.Errorf("%w: TypeCodecFunc.ParseFunc is nil", ErrServiceRegistration)
	}

	return h.ParseFunc(value, tag)
}

func (h TypeCodecFunc) Default(tag FlagTag) any {
	if h.DefaultFunc == nil {
		return nil
	}

	return h.DefaultFunc(tag)
}

// typeRegistry maps reflect.Type or reflect.Kind to TypeCodecs.
type typeRegistry struct {
	mu           sync.RWMutex
	byType       map[reflect.Type]TypeCodec
	byKind       map[reflect.Kind]TypeCodec
	countHandler TypeCodec
	owned        bool          // true if this instance owns its maps (can mutate)
	parent       *typeRegistry // nil when owned; shared source for COW reads
}

func (r *typeRegistry) isCowOwned() bool {
	return r.owned
}

func (r *typeRegistry) cowParent() (*typeRegistry, bool) {
	return r.parent, r.parent != nil
}

func (r *typeRegistry) cowLock() {
	r.mu.RLock()
}

func (r *typeRegistry) cowUnlock() {
	r.mu.RUnlock()
}

// globalTypeRegistry is the default registry with all built-in types.
var globalTypeRegistry = newTypeRegistry()

func newTypeRegistry() *typeRegistry {
	r := &typeRegistry{
		byType: make(map[reflect.Type]TypeCodec),
		byKind: make(map[reflect.Kind]TypeCodec),
		owned:  true,
	}

	r.registerKinds()
	r.registerCustomTypes()

	return r
}

// lookupHandler finds the TypeCodec for a given reflect.Type.
// For copy-on-write instances (owned=false), delegates to the parent registry.
func (r *typeRegistry) lookupHandler(typ reflect.Type) (TypeCodec, bool) {
	r.mu.RLock()

	if r.owned {
		defer r.mu.RUnlock()

		if h, ok := r.byType[typ]; ok {
			return h, true
		}

		if h, ok := r.byKind[typ.Kind()]; ok {
			return h, true
		}

		return nil, false
	}

	parent := r.parent
	r.mu.RUnlock()

	return parent.lookupHandler(typ)
}

// share returns a copy-on-write view of this registry.
// The returned instance reads from this registry's maps until the first write,
// at which point it clones lazily. This avoids the clone cost for the common
// case where no per-instance customization is used.
func (r *typeRegistry) share() *typeRegistry {
	return cowShare(r, func(root *typeRegistry) *typeRegistry {
		return &typeRegistry{
			countHandler: root.countHandler,
			owned:        false,
			parent:       root,
		}
	})
}

// register adds or replaces a TypeCodec for a specific reflect.Type.
// For copy-on-write instances, triggers a lazy clone on first write.
func (r *typeRegistry) register(typ reflect.Type, handler TypeCodec) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.owned && r.parent != nil {
		r.parent.mu.RLock()
		r.byType = maps.Clone(r.parent.byType)
		r.byKind = maps.Clone(r.parent.byKind)
		r.parent.mu.RUnlock()
		r.parent = nil
		r.owned = true
	}

	r.byType[typ] = handler
}

// RegisterTypeCodec registers a custom TypeCodec for a specific reflect.Type.
// This writes to the global defaults template; new FlagRegistries will include
// this handler. For per-instance registration, use FlagRegistry.RegisterTypeCodec.
// Returns an error if typ or handler is nil.
func RegisterTypeCodec(typ reflect.Type, handler TypeCodec) error {
	if typ == nil {
		return fmt.Errorf("%w: typ is nil", ErrServiceRegistration)
	}

	if handler == nil {
		return fmt.Errorf("%w: handler is nil for type %v", ErrServiceRegistration, typ)
	}

	globalTypeRegistry.register(typ, handler)

	return nil
}

// handledByTypeRegistry checks whether the given type has a handler in the given registry.
func handledByTypeRegistry(tr *typeRegistry, typ reflect.Type) bool {
	_, ok := tr.lookupHandler(typ)

	return ok
}

// dispatchRegister dispatches flag registration to the TypeCodec registry.
// Every flag kind is registered through here — the count handler, a type or
// kind handler, and the string fallback — so this is the one place a usage
// text is completed with the values the flag is validated against (issue
// #43): a kind cannot be validated against a list its usage fails to show.
func dispatchRegister(tr *typeRegistry, flags *pflag.FlagSet, tag FlagTag) error {
	tag.Help = tagHelpWithValues(tag)

	if tag.Count {
		if tr.countHandler != nil {
			err := tr.countHandler.Register(flags, tag)
			if err != nil {
				return fmt.Errorf("registering count flag %q: %w", tag.Name, err)
			}

			return nil
		}
	}

	h, ok := tr.lookupHandler(tag.Type)
	if !ok {
		registerStringFlag(flags, tag.Name, tag.Short, tag.Default, tag.Help)

		return nil
	}

	if hf, isFunc := h.(TypeCodecFunc); isFunc && hf.RegisterFunc == nil {
		return fmt.Errorf(
			"%w: type handler for %s has nil RegisterFunc; it would register nothing and the flag %q would silently vanish",
			ErrServiceRegistration,
			tag.Type,
			tag.Name,
		)
	}

	err := h.Register(flags, tag)
	if err != nil {
		return fmt.Errorf("registering flag %q: %w", tag.Name, err)
	}

	return nil
}

// dispatchParse dispatches value parsing to the TypeCodec registry.
// Returns an error if the parsed value type doesn't match the target field type.
func dispatchParse(tr *typeRegistry, value string, tag FlagTag) (any, error) {
	h, ok := tr.lookupHandler(tag.Type)
	if !ok {
		return value, nil
	}

	parsed, err := h.Parse(value, tag)
	if err != nil {
		return nil, fmt.Errorf("value=%q, field=%q: %w", value, tag.Field, err)
	}

	parsedVal := reflect.ValueOf(parsed)
	if parsedVal.IsValid() && !parsedVal.Type().AssignableTo(tag.Type) &&
		!parsedVal.Type().ConvertibleTo(tag.Type) {
		return nil, fmt.Errorf("value=%q: dispatchParse: type handler returned %s, field %q requires %s: %w",
			value, parsedVal.Type(), tag.Field, tag.Type, ErrUnsupportedConversion)
	}

	return parsed, nil
}

// dispatchDefault dispatches default value computation to the TypeCodec registry.
func dispatchDefault(tr *typeRegistry, tag FlagTag) any {
	if tag.Default == "" {
		return reflect.Zero(tag.Type).Interface()
	}

	h, ok := tr.lookupHandler(tag.Type)
	if !ok {
		return tag.Default
	}

	def := h.Default(tag)

	defVal := reflect.ValueOf(def)
	if defVal.IsValid() && defVal.Type().ConvertibleTo(tag.Type) {
		return defVal.Convert(tag.Type).Interface()
	}

	return def
}
