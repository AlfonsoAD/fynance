package feature_test

import (
	"context"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestAdministrativeChangesAreAudited(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	as := client.ActingAs(&alice)
	as.Delete(home + "/agreement").AssertValid()
	client.ActingAs(&bob).Delete(home + "/agreement").AssertForbidden()
	as.Post(home+"/invitations", url.Values{"email": {"not-an-email"}, "role": {"member"}}).AssertInvalid("email")

	as.Post(home+"/invitations", url.Values{"email": {"carol@example.test"}, "role": {"member"}}).AssertValid()
	as.Get(home + "/export/movements.csv").AssertOK()

	got, err := db.Select[string](client.Context(), `select action from audit_events order by id`)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"agreement.end", "invitation.create", "export.download"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if err := db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := db.Exec(ctx, `delete from audit_events`)
		return err
	}); err == nil {
		t.Error("audit events could be deleted")
	}
}
