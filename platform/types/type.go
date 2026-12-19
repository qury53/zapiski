package types

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type Nullable[T any] struct {
	Set   bool
	Value *T
}

func ToNullableFromPtr[T any](ptr *T) Nullable[T] {
	if ptr == nil {
		return Nullable[T]{
			Value: nil,
			Set:   false,
		}
	}
	return Nullable[T]{
		Value: ptr,
		Set:   true,
	}
}

func ToNullable[T any](val T) Nullable[T] {
	return Nullable[T]{
		Value: &val,
		Set:   true,
	}
}

func TimestampToNullable(ts *timestamppb.Timestamp) Nullable[time.Time] {
	if ts == nil {
		return Nullable[time.Time]{
			Value: nil,
			Set:   false,
		}
	}

	t := ts.AsTime()
	return Nullable[time.Time]{
		Value: &t,
		Set:   true,
	}
}
