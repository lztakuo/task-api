package jwt

import (
	"testing"
	"time"
)

func TestSign(t *testing.T) {
	userID := 1
	secret := "secret"
	token, err := Sign(userID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(token)
}

func TestVerify(t *testing.T) {
	userID := 7
	secret := "secret"
	token, err := Sign(userID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	id, err := Verify(token, secret)
	if err != nil {
		t.Fatal(err)
	}
	if userID != id {
		t.Fatal("invalid userID")
	}
}

func TestVerifyWrongSecret(t *testing.T) {
	userID := 1
	secret := "secret"
	wrongSecret := "wrong-secret"
	token, err := Sign(userID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Verify(token, wrongSecret)
	if err == nil {
		t.Fatal("should reject wrong secret")
	}
}

func TestVerifyExpired(t *testing.T) {
	id := 100
	secret := "test-verify-expired-secret"
	tokenExpired := "token expired"
	token, err := Sign(id, secret, -time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Verify(token, secret)
	if err == nil {
		t.Fatal("should reject expired token")
	}
	if err.Error() != tokenExpired {
		t.Fatalf(
			"error is %s: want %s",
			err.Error(),
			tokenExpired,
		)
	}
}
