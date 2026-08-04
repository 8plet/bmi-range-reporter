# bmi-range-reporter

Small command-line BMI reporter for quick checks from a terminal. It accepts metric or imperial measurements and prints one rounded BMI value with its category.

## Behaviour

- Metric input: `--kg` with `--cm`.
- Imperial input: `--lb` with `--in`.
- Mixing metric and imperial weight or height flags is rejected.
- BMI is rounded to one decimal place for display.
- Categories follow standard adult ranges: underweight (<18.5), normal (18.5 to <25), overweight (25 to <30), obese (>=30).
- Non-positive measurements are rejected before calculation.
- Missing weight or height flags return a short error message and exit code 1.

## Usage

```sh
go run . --kg 70 --cm 175
```

```text
BMI 22.9 (normal)
```

Imperial example:

```sh
go run . --lb 154 --in 69
```

```text
BMI 22.7 (normal)
```

To install the command:

```sh
go install github.com/8plet/bmi-range-reporter@latest
```

## Caveats

The category table is intended for adults and is not medical advice. It does not account for age, sex, body composition, or pregnancy. Values are display-rounded, so category checks use the unrounded BMI.

## Tests

```sh
go test ./...
```
