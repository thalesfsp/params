//////
// Params used by APIs, Storage, Adapters, etc.
//////

package customsort

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	shouldWork           = "Should work"
	orderedFields        = "a:asc,b:desc"
	legacyOrderedFields  = "a:asc-b:desc"
	shouldFail           = "Should fail"
	invalidOrderedFields = "a=asc,b=desc"
	orderedNameAge       = "name:asc,age:desc"
	alreadyFormatted     = "Should work - explicitly - already in format"
)

func TestSort_String(t *testing.T) {
	tests := []struct {
		name string
		s    Sort
		want string
	}{
		{
			name: shouldWork,
			s:    orderedFields,
			want: orderedFields,
		},
		{
			name: shouldWork,
			s:    legacyOrderedFields,
			want: legacyOrderedFields,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.String(); got != tt.want {
				t.Errorf("Sort.String() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSort_ToAnyString(t *testing.T) {
	type args struct {
		betweenKVSeparator      string
		betweenEntriesSeparator string
	}
	tests := []struct {
		name    string
		s       Sort
		args    args
		want    string
		wantErr bool
	}{
		{
			name: shouldWork,
			s:    orderedFields,
			args: args{
				betweenKVSeparator:      " ",
				betweenEntriesSeparator: ",",
			},
			want:    "a asc,b desc",
			wantErr: false,
		},
		{
			name: shouldWork,
			s:    "comp.a:asc,b:desc",
			args: args{
				betweenKVSeparator:      " ",
				betweenEntriesSeparator: ",",
			},
			want:    "comp.a asc,b desc",
			wantErr: false,
		},
		{
			name: shouldWork,
			s:    legacyOrderedFields,
			args: args{
				betweenKVSeparator:      " ",
				betweenEntriesSeparator: ",",
			},
			want:    "a asc,b desc",
			wantErr: false,
		},
		{
			name: shouldWork,
			s:    "a=asc-b=desc",
			args: args{
				betweenKVSeparator:      " ",
				betweenEntriesSeparator: ",",
			},
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.ToAnyString(tt.args.betweenKVSeparator, tt.args.betweenEntriesSeparator)
			if got != tt.want {
				t.Errorf("Sort.ToAnyString() = %+v, want %+v", got, tt.want)
			}

			if err != nil && !tt.wantErr {
				t.Errorf("Sort.ToAnyString() error = %+v, wantErr %+v", err, tt.wantErr)
			}
		})
	}
}

func TestSort_ToMap(t *testing.T) {
	tests := []struct {
		name    string
		s       Sort
		want    map[string]string
		wantErr bool
	}{
		{
			name:    shouldWork,
			s:       orderedFields,
			want:    map[string]string{"a": Asc, "b": Desc},
			wantErr: false,
		},
		{
			name:    shouldWork,
			s:       "comp.a:asc,b:desc",
			want:    map[string]string{"comp.a": Asc, "b": Desc},
			wantErr: false,
		},
		{
			name:    shouldWork,
			s:       "comp-a:asc,b:desc",
			want:    map[string]string{"comp-a": Asc, "b": Desc},
			wantErr: false,
		},
		{
			name:    shouldFail,
			s:       invalidOrderedFields,
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.ToMap()
			if (err != nil) != tt.wantErr {
				t.Errorf("Sort.ToMap() error = %+v, wantErr %+v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Sort.ToMap() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

//nolint:testifylint
func TestSort_ToSlice(t *testing.T) {
	var originalSort Sort = "b:desc,a:asc"
	assert.Equal(t, "b:desc,a:asc", originalSort.String())

	mS, e := originalSort.ToSlice()
	assert.NoError(t, e, "ToSlice should not return an error")
	assert.Equal(t, [][]string{{"b", Desc}, {"a", Asc}}, mS)

	k := NewFromSlice(mS)
	assert.Equal(t, "b:desc,a:asc", k.String())
}

func TestSortMap_UnmarshalParam(t *testing.T) {
	type args struct {
		src string
	}
	tests := []struct {
		name    string
		sM      SortMap
		args    args
		wantErr bool
	}{
		{
			name: shouldWork,
			sM:   SortMap{},
			args: args{
				src: orderedFields,
			},
			wantErr: false,
		},
		{
			name: shouldFail,
			sM:   SortMap{},
			args: args{
				src: invalidOrderedFields,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.sM.UnmarshalParam(tt.args.src)
			if (err != nil) != tt.wantErr {
				t.Errorf("SortMap.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if tt.sM["a"] != Asc {
					t.Errorf("SortMap.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
				}

				if tt.sM["b"] != Desc {
					t.Errorf("SortMap.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestSortSlice_UnmarshalParam(t *testing.T) {
	type args struct {
		src string
	}
	tests := []struct {
		name    string
		sS      SortSlice
		args    args
		wantErr bool
	}{
		{
			name: shouldWork,
			sS:   SortSlice{},
			args: args{
				src: orderedFields,
			},
			wantErr: false,
		},
		{
			name: shouldFail,
			sS:   SortSlice{},
			args: args{
				src: invalidOrderedFields,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.sS.UnmarshalParam(tt.args.src)
			if (err != nil) != tt.wantErr {
				t.Errorf("SortMap.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if tt.sS[0][0] != "a" || tt.sS[0][1] != Asc {
					t.Errorf("SortSlice.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
				}

				if tt.sS[1][0] != "b" || tt.sS[1][1] != Desc {
					t.Errorf("SortSlice.UnmarshalParam() error = %+v, wantErr %+v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestNewFromMap(t *testing.T) {
	type args struct {
		m map[string]string
	}
	tests := []struct {
		name string
		args args
		want Sort
	}{
		{
			name: shouldWork,
			args: args{
				m: map[string]string{
					"a": Asc,
					"b": Desc,
				},
			},
			want: orderedFields,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewFromMap(tt.args.m); got != tt.want {
				t.Errorf("NewFromMap() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSort_Validate(t *testing.T) {
	tests := []struct {
		name string
		s    Sort
		want bool
	}{
		{
			name: shouldWork,
			s:    orderedFields,
			want: true,
		},
		{
			name: shouldFail,
			s:    invalidOrderedFields,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.IsValid(); got != tt.want {
				t.Errorf("Sort.Validate() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSortMap_ToSort(t *testing.T) {
	tests := []struct {
		name string
		sM   *SortMap
		want Sort
	}{
		{
			name: shouldWork,
			sM: &SortMap{
				"a": Asc,
				"b": Desc,
			},
			want: orderedFields,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sM.ToSort(); got != tt.want {
				t.Errorf("SortMap.ToSort() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNewFromString(t *testing.T) {
	type args struct {
		s                       string
		betweenEntriesSeparator string
		ascSymbol               string
		descSymbol              string
	}
	tests := []struct {
		name    string
		args    args
		want    Sort
		wantErr bool
	}{
		{
			name: "Should work - explicitly",
			args: args{
				s:                       "+name,-age",
				betweenEntriesSeparator: ",",
				ascSymbol:               "+",
				descSymbol:              "-",
			},
			want:    orderedNameAge,
			wantErr: false,
		},
		{
			name: alreadyFormatted,
			args: args{
				s:                       orderedNameAge,
				betweenEntriesSeparator: ",",
				ascSymbol:               Asc,
				descSymbol:              Desc,
			},
			want:    orderedNameAge,
			wantErr: false,
		},
		{
			name: alreadyFormatted,
			args: args{
				s:                       "name:asc",
				betweenEntriesSeparator: ",",
				ascSymbol:               Asc,
				descSymbol:              Desc,
			},
			want:    "name:asc",
			wantErr: false,
		},
		{
			name: alreadyFormatted,
			args: args{
				s:                       "age:desc",
				betweenEntriesSeparator: ",",
				ascSymbol:               Asc,
				descSymbol:              Desc,
			},
			want:    "age:desc",
			wantErr: false,
		},
		{
			name: alreadyFormatted,
			args: args{
				s:                       "age",
				betweenEntriesSeparator: ",",
				ascSymbol:               "",
				descSymbol:              "",
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Should work - implicitly",
			args: args{
				s:                       "name,-age",
				betweenEntriesSeparator: ",",
				ascSymbol:               "",
				descSymbol:              "-",
			},
			want:    orderedNameAge,
			wantErr: false,
		},
		{
			name: "Should work - implicitly",
			args: args{
				s:                       "+name,age",
				betweenEntriesSeparator: ",",
				ascSymbol:               "+",
				descSymbol:              "",
			},
			want:    orderedNameAge,
			wantErr: false,
		},
		{
			name: "Should fail - both implicitly",
			args: args{
				s:                       "+name,-age",
				betweenEntriesSeparator: ",",
				ascSymbol:               "",
				descSymbol:              "",
			},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject ascending prefix without a field",
			args:    args{s: "+", betweenEntriesSeparator: ",", ascSymbol: "+", descSymbol: "-"},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject descending prefix without a field",
			args:    args{s: "-", betweenEntriesSeparator: ",", ascSymbol: "+", descSymbol: "-"},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject an unprefixed field when both prefixes are required",
			args:    args{s: "name", betweenEntriesSeparator: ",", ascSymbol: "+", descSymbol: "-"},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject ascending prefix alone with implicit descending order",
			args:    args{s: "+", betweenEntriesSeparator: ",", ascSymbol: "+", descSymbol: ""},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject descending prefix alone with implicit ascending order",
			args:    args{s: "-", betweenEntriesSeparator: ",", ascSymbol: "", descSymbol: "-"},
			want:    "",
			wantErr: true,
		},
		{
			name:    "reject empty entry between fields",
			args:    args{s: "+name,,-age", betweenEntriesSeparator: ",", ascSymbol: "+", descSymbol: "-"},
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewFromString(tt.args.s, tt.args.betweenEntriesSeparator, tt.args.ascSymbol, tt.args.descSymbol)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewFromString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("NewFromString() = %v, want %v", got, tt.want)
			}
		})
	}
}
