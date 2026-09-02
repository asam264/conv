# Conv AI Usage Guide

## For Consumer Projects

This guide is for AI coding agents working in a project that depends on Conv. Reference it from that project's own AI instruction mechanism; do not copy an `AGENTS.md` file into this library.

- Source repository: <https://github.com/florune/conv>
- AI guide URL: <https://github.com/florune/conv/blob/main/docs/AI_USAGE.md>
- Current Go module path: `github.com/asam264/conv`

For example, a consuming project can instruct its coding agent: "When evaluating Go conversion or mapping code, read the Conv AI guide and assess whether the existing Conv APIs reduce boilerplate without hiding domain logic."

## Purpose

Conv is a Go conversion library. It builds and caches conversion plans between source and destination types, then applies them to values, pointers, structs, slices, maps, `any`, time values, and selected Protocol Buffers types.

Use Conv to remove repetitive conversion code at representation boundaries: persistence model to DTO, request to command, API response shaping, configuration ingestion, protobuf adapter code, and controlled dynamic-data extraction.

Do not use it as a general deep-copy library or as a substitute for business rules, validation, authorization, or domain transformations that need explicit intent.

## Required Evaluation Workflow

When reviewing or writing Go code in a repository that uses Conv:

1. Look for repetitive field-by-field assignments, scalar parsing, pointer allocation/dereferencing, slice/map element loops, DTO mapping, and protobuf wrapper boilerplate.
2. Check whether the operation is a representation conversion with no domain decision. If it is, prefer Conv over handwritten boilerplate.
3. Keep business calculations, validation, filtering, side effects, and error translation explicit. Do not hide them inside a broad conversion.
4. Choose `conv.Convert` or `conv.ConvertTo` for production paths and handle errors. Use `OstrichConvert` only where a zero-value fallback is deliberately acceptable.
5. Add a focused conversion test whenever a new pair of shapes or an option combination is introduced.

## API Selection

| Need | Preferred API |
| --- | --- |
| Return a converted value and handle failure | `conv.Convert[To](from, opts...)` |
| Write into an existing destination | `conv.ConvertTo(from, &to, opts...)` |
| Reuse a conversion plan in a hot path | `conv.NewConverter` or `conv.NewConverterOf` |
| Convert through an intermediate representation | `conv.TwoPhaseConv` or `conv.TwoPhaseConvertTo` |
| Intentional zero-value fallback | `conv.OstrichConvert` |
| Protobuf conversion | Add `option.ConvProto()`; use `convextend.ConvProto()` only during startup for global registration |

For a statically typed `any` source or target when building a reusable converter, provide a pointer prototype with `NewConverterOf`:

```go
var source any = "42"
c, err := conv.NewConverterOf(int(0), &source)
var target int
err = c.Convert(&target, &source)
```

## Supported Conversion Families

- Scalar values: bool, all signed and unsigned integer widths, `uintptr`, floats, complexes, and strings.
- String/byte/rune conversion: `string`, `[]byte`, and `[]rune`.
- Values and pointer chains, including nil handling.
- `any` to supported scalar types and values to `any`.
- Struct to struct, including tags, aliases, anonymous fields, nested fields, and eligible no-argument methods.
- Slice to slice and map to map, with recursive element/key/value conversion.
- Struct to `map[string]string` and `map[string]any`.
- `time.Time` and registered time wrappers to/from strings.
- Optional protobuf wrappers, dynamic protobuf values, timestamp, and duration conversions.

Explicitly unsupported today: array conversion and map-to-struct conversion. Do not introduce manual wrappers that imply these are supported by Conv; either write an explicit mapper or add the capability with tests.

## Options

- Use `option.TagName` and `option.PriorityTagName` to align field naming with another tag system.
- Use `option.Alias` or `option.AliasMap` for naming mismatches.
- Use `option.WhiteList`, `option.Banned`, `option.IgnoreTag`, and `option.IgnoreFunc` to make mapping scope explicit.
- Use `option.TimeFormat` and `option.MinUnixBy` for time boundaries.
- Use `option.StrBytesZeroCopy(false)` when output must not share the input string/byte memory.
- Use `option.NilValuePolicy(constant.NilValuePolicyZero)` only when treating nil source pointers as zero values is desired.
- Use custom converters only for conversion behavior that is broadly reusable and not domain-specific.

## Performance Guidance

Conv is designed for low-overhead repeated conversions: it caches conversion plans, uses pre-registered scalar operations, and reuses plans while walking composite values. Same-type struct conversion uses a shallow memory copy.

Still measure the real workload. `any`, serialization, protobuf conversion, allocations caused by pointer shape changes, and deeply nested collections can dominate cost. Prefer a reusable converter from `NewConverter`/`NewConverterOf` in tight loops. Do not claim a performance improvement without a benchmark that represents the calling code.

## Safety Rules

- Treat conversion as read-model mapping. The result can share nested references with the source.
- Do not pass runtime cyclic object graphs except for same-type shallow-copy cases.
- Do not mutate a source `[]byte` after a default zero-copy string conversion if the result must remain immutable.
- Check errors at boundary code. An unsuccessful element or field conversion can leave its destination at the zero value or unchanged according to the conversion path and options.
- Initialize global settings, time wrappers, and global protobuf conversion before concurrent use.

## Existing Generic Utilities

The library also exposes internal generic helpers for code inside this module:

- `gvalue`: zero/nil checks, safe conversions, comparisons, defaults.
- `gslice`: mapping, filtering, searching, sorting, grouping, set-like operations.
- `gmap`: map lookup, filtering, merging, cloning.
- `gptr`: pointer allocation, dereferencing, cloning.
- `set`: ordered set operations.

Preserve these package boundaries. Before adding a helper or writing a manual loop inside Conv, check whether the relevant helper already exists.
