package algebra

import (
	"errors"
	"math/big"
)

var ErrQuaternionOverflow = errors.New("quaternion result exceeds int64 range")

type Quaternion struct {
	A int64
	B int64
	C int64
	D int64
}

func (q Quaternion) Norm() *big.Int {
	norm := new(big.Int)

	components := []int64{q.A, q.B, q.C, q.D}
	for _, component := range components {
		x := big.NewInt(component)
		x.Mul(x, x)
		norm.Add(norm, x)
	}

	return norm
}

func (q Quaternion) Conjugate() (Quaternion, error) {
	negate := func(x int64) (int64, error) {
		if x == -1<<63 {
			return 0, ErrQuaternionOverflow
		}
		return -x, nil
	}

	b, err := negate(q.B)
	if err != nil {
		return Quaternion{}, err
	}
	c, err := negate(q.C)
	if err != nil {
		return Quaternion{}, err
	}
	d, err := negate(q.D)
	if err != nil {
		return Quaternion{}, err
	}

	return Quaternion{A: q.A, B: b, C: c, D: d}, nil
}

func (q Quaternion) Add(r Quaternion) (Quaternion, error) {
	values, err := checkedValues(
		new(big.Int).Add(big.NewInt(q.A), big.NewInt(r.A)),
		new(big.Int).Add(big.NewInt(q.B), big.NewInt(r.B)),
		new(big.Int).Add(big.NewInt(q.C), big.NewInt(r.C)),
		new(big.Int).Add(big.NewInt(q.D), big.NewInt(r.D)),
	)
	if err != nil {
		return Quaternion{}, err
	}
	return values, nil
}

func (q Quaternion) Mul(r Quaternion) (Quaternion, error) {
	a := new(big.Int).Sub(
		new(big.Int).Sub(
			new(big.Int).Sub(
				product(q.A, r.A),
				product(q.B, r.B),
			),
			product(q.C, r.C),
		),
		product(q.D, r.D),
	)

	b := new(big.Int).Add(
		new(big.Int).Add(
			product(q.A, r.B),
			product(q.B, r.A),
		),
		new(big.Int).Sub(
			product(q.C, r.D),
			product(q.D, r.C),
		),
	)

	c := new(big.Int).Add(
		new(big.Int).Sub(
			product(q.A, r.C),
			product(q.B, r.D),
		),
		new(big.Int).Add(
			product(q.C, r.A),
			product(q.D, r.B),
		),
	)

	d := new(big.Int).Add(
		new(big.Int).Add(
			product(q.A, r.D),
			product(q.B, r.C),
		),
		new(big.Int).Sub(
			product(q.D, r.A),
			product(q.C, r.B),
		),
	)

	values, err := checkedValues(a, b, c, d)
	if err != nil {
		return Quaternion{}, err
	}
	return values, nil
}

func product(a, b int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
}

func checkedValues(a, b, c, d *big.Int) (Quaternion, error) {
	values := []*big.Int{a, b, c, d}
	out := make([]int64, 4)

	for i, value := range values {
		if !value.IsInt64() {
			return Quaternion{}, ErrQuaternionOverflow
		}
		out[i] = value.Int64()
	}

	return Quaternion{
		A: out[0],
		B: out[1],
		C: out[2],
		D: out[3],
	}, nil
}