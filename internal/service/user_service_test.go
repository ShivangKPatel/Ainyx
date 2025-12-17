package service

import (
	"testing"
	"time"

	db "ainyx.com/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestCalculateAge_ExactBirthday(t *testing.T) {
    dob := time.Now().AddDate(-30, 0, 0)
    got := CalculateAge(dob)
    want := 30
    if got != want {
        t.Fatalf("CalculateAge() = %d, want %d (dob=%v)", got, want, dob)
    }
}

func TestToUserResponse_BasicMappingAndAge(t *testing.T) {
    dob := time.Now().AddDate(-20, 0, 0)
    u := db.User{
        ID:   1,
        Name: "Alice",
        Dob:  pgtype.Date{Time: dob},
    }

    resp := ToUserResponse(u)

    if resp.ID != u.ID {
        t.Errorf("ID mismatch: got %d, want %d", resp.ID, u.ID)
    }
    if resp.Name != u.Name {
        t.Errorf("Name mismatch: got %q, want %q", resp.Name, u.Name)
    }

	if resp.DOB.Format("2006-01-02") != dob.Format("2006-01-02") {
        t.Errorf("DOB mismatch: got %v, want %v", resp.DOB, dob)
    }
    if resp.Age != 20 {
        t.Errorf("Age mismatch: got %d, want %d", resp.Age, 20)
    }
}
