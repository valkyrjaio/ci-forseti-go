<p align="center"><a href="https://valkyrja.io" target="_blank">
    <img src="https://raw.githubusercontent.com/valkyrjaio/art/refs/heads/26.x/long-banner/orange/go.png" width="100%">
</a></p>

# Valkyrja Forseti (Go)

The Go harness for the test vectors of
[`valkyrjaio/forseti`][forseti url]. A vector states one behavior of Valkyrja as
data, and every language port runs the same vectors.

<p>
    <a href="https://pkg.go.dev/github.com/valkyrjaio/ci-forseti-go/v27"><img src="https://pkg.go.dev/badge/github.com/valkyrjaio/ci-forseti-go/v27.svg" alt="Go Reference"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/releases"><img src="https://img.shields.io/github/v/release/valkyrjaio/ci-forseti-go" alt="Latest Version"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/blob/master/LICENSE.md"><img src="https://img.shields.io/github/license/valkyrjaio/ci-forseti-go.svg" alt="License"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/actions/workflows/ci.yml?query=branch%3Amaster"><img src="https://github.com/valkyrjaio/ci-forseti-go/actions/workflows/ci.yml/badge.svg?branch=master" alt="CI Status"></a>
    <a href="https://coveralls.io/github/valkyrjaio/ci-forseti-go?branch=master"><img src="https://coveralls.io/repos/github/valkyrjaio/ci-forseti-go/badge.svg?branch=master" alt="Coverage Status"></a>
    <a href="https://sonarcloud.io/summary/new_code?id=valkyrjaio_ci-forseti-go"><img src="https://sonarcloud.io/api/project_badges/measure?project=valkyrjaio_ci-forseti-go&metric=sqale_rating" alt="Maintainability Rating"></a>
</p>

Installation
------------

```bash
go get github.com/valkyrjaio/ci-forseti-go/v27
```

Import the package only from a `_test.go` file or a `fixtures` package, so that no
application compiles it.

Usage
-----

A repository that runs the vectors has a `parity.json` at its root. The file
pins a revision of Forseti, and it declares the components that must pass:

```json
{
  "vectors": "0123456789abcdef0123456789abcdef01234567",
  "components": ["container"]
}
```

`VALKYRJA_VECTORS_PATH` names a checkout of Forseti at that revision. The
package reads the checkout, and it never downloads one.

`VectorReporter` runs the cases of one operation. Each case is a subtest with the
id of the case:

```go
import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

func newReporter(t *testing.T) *vector.VectorReporter {
	t.Helper()

	// A nil environment is the one of the process.
	forseti, err := checkout.NewCheckoutFromEnvironment(nil)
	if err != nil {
		t.Fatal(err)
	}

	// The manifest is relative to the directory of the test, and the source
	// directory is relative to this file.
	loader := vector.NewVectorLoader(forseti, manifest.NewManifest("../parity.json"))
	runner := vector.NewVectorRunner(vector.NewCodeTrees(".."), nil)

	return vector.NewVectorReporter(loader, runner)
}

func TestGreet(t *testing.T) {
	newReporter(t).RunVectors(t, "sample.greeter.greet", func(input any) (any, error) {
		name, err := vector.ReadString(input)
		if err != nil {
			return nil, err
		}

		return greeter.Greet(name)
	})
}
```

A gap and a skip mark the test as skipped. A failure and a defect fail it.

A map in an input whose only key is `fixture` becomes the path of a copy, so a
test can change the file. Go removes the copies when the test ends.

Warning: the test cache of Go does not see a change inside the checkout. Run the
tests again with `-count=1` after you change a vector or a fixture:

```bash
go test -count=1 ./...
```

Each `Read` function reads a value of an input as the type that the test needs.
A value of another type is a defect of the test, so a vector that changes its
shape never passes by accident:

```go
values, err := vector.ReadMap(input)
if err != nil {
	return nil, err
}

path, err := vector.ReadString(values["path"])
if err != nil {
	return nil, err
}

// A *int, which is nil for null and for a key that the map does not hold.
length, err := vector.ReadOptional(values["length"], vector.ReadInteger)
if err != nil {
	return nil, err
}

mode, err := vector.ReadName(values["mode"], map[string]Mode{"READ": ModeRead, "WRITE": ModeWrite})
if err != nil {
	return nil, err
}
```

`VectorRunner` checks each case. It gives the input to your function, and compares
the result with the case. `Check` does this for one case, and returns an `Outcome`.

Return the whole result as plain Go values, such as strings, numbers, slices and
maps. A nil slice is an empty list, and a nil pointer is null. A struct equals
nothing, so put the fields that the case names in a map.

- `vector.AnyOrder(list)` marks a list whose order does not count.
- `vector.NewUnsupportedError(reason)` reports that your code lacks the
  operation.

An error satisfies a case by the name of its type: `NotFoundError` is
`NotFoundException` in a vector, and a wrapped error counts too. An error of the
standard library has no such name, and neither has one of a module whose path
starts with no domain, such as `module app`. The second argument of
`NewVectorRunner` gives the name of an error, where yours follow another rule.

Warning: any returned error satisfies a case that only expects a failure. Return
`exception.NewVectorDefectError(reason)` for a mistake of the test itself.

A panic never satisfies a case. `NewCodeTrees` takes the directory of your code,
relative to the file that calls it. A panic in a `_test.go` file, or in a
`fixtures` package under that directory, is a defect of the test. Any other panic
in that directory is a failure of your code.

`RunSteps` runs a case that holds a list of calls on one object. Your function runs
one step, and the steps of the case give the list of results:

```go
reporter.RunVectors(t, "sample.counter.run", func(input any) (any, error) {
	values, err := vector.ReadMap(input)
	if err != nil {
		return nil, err
	}

	counter := NewCounter()

	return reporter.GetRunner().RunSteps(values["steps"], func(step data.VectorStep) (any, error) {
		switch step.Call {
		case "add":
			number, err := vector.ReadInteger(step.GetArgument(0))
			if err != nil {
				return nil, err
			}

			return nil, counter.Add(number)
		case "total":
			return counter.Total(), nil
		default:
			return nil, exception.NewVectorDefectError("The test maps no call " + step.Call)
		}
	}, nil)
})
```

- `step.On` names the object of the step, and it is `parent` where the step names
  none.
- The last argument turns a raw result into plain values, such as an object into
  its name. `RunSteps` runs the step `same` itself, and compares the raw results.
  Return a pointer to an object, and give its type at least one field, because Go
  can give two objects of an empty type one address.
- An error of an earlier step never satisfies a case that expects an error.
- `RunNestedSteps` runs the steps that a call receives, such as the steps of a
  factory. `step.On` is empty there where the step names no object.

`VectorParity` checks the repository itself. Each check gives an `Outcome`, and
`AssertOutcome` reports it to the test:

- `PinnedRevision()`: the checkout is at the pinned revision, with no local
  change.
- `KnownComponents()` and `KnownAdapters()`: Forseti has vectors for each
  component and each adapter that `parity.json` declares.
- `Consumers()`: the tests use each operation of a component. It takes the list
  of the operations that the tests use, and `GetConsumedOperations()` reads that
  list from the source of the tests.

`AssertOutcome` ends the test for any other status than a pass, so give each check
a test of its own. `newParity` is a function of your own that calls
`vector.NewVectorParity(forseti, manifest, nil)`. The test cache of Go does not see
a new revision, so run these checks with `-count=1`:

```go
func TestThePinnedRevision(t *testing.T) {
	vector.AssertOutcome(t, newParity(t).PinnedRevision())
}

func TestTheConsumers(t *testing.T) {
	parity := newParity(t)

	operations, err := parity.GetConsumedOperations("..")
	if err != nil {
		t.Fatal(err)
	}

	vector.AssertOutcome(t, parity.Consumers("container", operations))
}
```

Write the operation as a literal string. An operation in a constant or a
variable does not count. Where your tests load the cases through a function of
your own, name it `RunVectors` and take the operation as the second argument:

```go
RunVectors(t, "container.manager.child-container.get-service", run)
```

`GetConsumedOperations()` reads each `_test.go` file and each `fixtures` package
under the directory. It leaves out these files, because
`go test ./...` does not run them:

- a name that starts with `.` or `_`
- the directories `testdata` and `vendor`
- another module
- a file whose build constraints do not match this machine. It knows no `-tags`
  and no `-race` flag, so an operation that only such a file uses counts as not
  used.

It does not read the `ignore` directive of `go.mod`, so an operation in an
ignored directory still counts.

A `VectorDefectError` reports a manifest, a checkout or a vector file that is not
valid, and a test file or a directory that cannot be read.
[`TEST_VECTOR_HARNESS.md`][harness url] holds the full rules.

Versioning and Release Process
------------------------------

This package follows [semantic versioning][semantic versioning url] with a
major release every year, and support for each major version for 2 years
from the date of release.

For more information see our
[Versioning and Release Process documentation][Versioning and Release Process url].

Contributing
------------

This package is an open-source, community-driven project.

See [`CONTRIBUTING.md`][contributing url] for the submission process and
[`VOCABULARY.md`][vocabulary url] for the terminology used across Valkyrja.

Security Issues
---------------

If you discover a security vulnerability, please follow our
[disclosure procedure][security vulnerabilities url].

License
-------

This package is open-source software licensed under the
[MIT license][MIT license url]. See [`LICENSE.md`](./LICENSE.md).

[forseti url]: https://github.com/valkyrjaio/forseti
[harness url]: https://github.com/valkyrjaio/architecture/blob/master/convention/TEST_VECTOR_HARNESS.md
[vocabulary url]: https://github.com/valkyrjaio/.github/blob/26.x/VOCABULARY.md
[contributing url]: https://github.com/valkyrjaio/.github/blob/26.x/CONTRIBUTING.md
[security vulnerabilities url]: https://github.com/valkyrjaio/.github/blob/26.x/SECURITY.md
[Versioning and Release Process url]: https://github.com/valkyrjaio/architecture/blob/26.x/convention/VERSIONING.md
[semantic versioning url]: https://semver.org/
[MIT license url]: https://opensource.org/licenses/MIT
