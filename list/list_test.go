package list

import (
	"reflect"
	"testing"

	"github.com/thalesfsp/params/v2/customsort"
)

func TestListParams_Validate(t *testing.T) {
	tests := []struct {
		name    string
		list    *List
		wantErr bool
	}{
		{
			name: "Should work",
			list: &List{
				Any:       nil,
				Count:     0,
				Routing:   nil,
				SearchRaw: "",
				Fields:    []string{"a", "b"},
				Limit:     1,
				Offset:    1,
				Search:    "ab",
				Sort:      [][]string{{"a", customsort.Asc}, {"b", customsort.Desc}},
			},
			wantErr: false,
		},
		{
			name: "Should fail - Fields - min 1",
			list: &List{
				Any:       nil,
				Count:     0,
				Limit:     0,
				Offset:    0,
				Routing:   nil,
				Search:    "",
				SearchRaw: "",
				Sort:      nil,
				Fields:    []string{},
			},
			wantErr: true,
		},
		{
			name: "Should fail - Limit - negative",
			list: &List{
				Any:       nil,
				Count:     0,
				Fields:    nil,
				Offset:    0,
				Routing:   nil,
				Search:    "",
				SearchRaw: "",
				Sort:      nil,
				Limit:     -1,
			},
			wantErr: true,
		},
		{
			name: "Should fail - Offset - negative",
			list: &List{
				Any:       nil,
				Count:     0,
				Fields:    nil,
				Limit:     0,
				Routing:   nil,
				Search:    "",
				SearchRaw: "",
				Sort:      nil,
				Offset:    -1,
			},
			wantErr: true,
		},
		{
			name: "Should fail - Sort - invalid order",
			list: &List{
				Any:       nil,
				Count:     0,
				Fields:    nil,
				Limit:     0,
				Offset:    0,
				Routing:   nil,
				Search:    "",
				SearchRaw: "",
				Sort:      [][]string{{"a", "asd"}},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.list.Sort == nil {
				if !customsort.NewFromSlice(tt.list.Sort).IsValid() && !tt.wantErr {
					t.Errorf("List.Sort.Validate() = %+v, want %+v", false, tt.wantErr)

					return
				}
			}

			if err := tt.list.Process(); (err != nil) != tt.wantErr && tt.list.Sort == nil {
				t.Errorf("List.Process() error = %+v, wantErr %+v", err, tt.wantErr)
			}
		})
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name              string
		want              *List
		wantErr           bool
		wantValidationErr bool
	}{
		{
			name: "Should work",
			want: &List{
				Any:       nil,
				Count:     0,
				Fields:    nil,
				Offset:    0,
				Routing:   nil,
				Search:    "",
				SearchRaw: "",
				Sort:      nil,
				Limit:     10,
			},
			wantErr:           false,
			wantValidationErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New()
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %+v, wantErr %+v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("New() = %+v, want %+v", got, tt.want)
			}

			if err := got.Process(); (err != nil) != tt.wantValidationErr {
				t.Errorf("List.Process() error = %+v, wantErr %+v", err, tt.wantErr)
			}
		})
	}
}
