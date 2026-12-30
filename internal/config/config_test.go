package config

import "testing"

func fijar(t *testing.T, dbURL, port string) {
	t.Helper()
	t.Setenv("DB_URL", dbURL)
	t.Setenv("PORT", port)
}

func TestLoadFaltaDBURL(t *testing.T) {
	fijar(t, "", "9000")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba un error sin DB_URL")
	}
}

func TestLoadPuertoPorDefectoYDinamico(t *testing.T) {
	fijar(t, "postgres://u:p@localhost/db?sslmode=disable", "")
	cfg, err := Load()
	if err != nil || cfg.Port != "8080" {
		t.Fatalf("por defecto: %+v %v", cfg, err)
	}
	fijar(t, "postgres://u:p@localhost/db?sslmode=disable", "9090")
	cfg, err = Load()
	if err != nil || cfg.Port != "9090" {
		t.Fatalf("dinámico: %+v %v", cfg, err)
	}
}

func TestLoadPuertoInvalido(t *testing.T) {
	for _, p := range []string{"abc", "0", "70000"} {
		fijar(t, "postgres://u:p@localhost/db", p)
		if _, err := Load(); err == nil {
			t.Errorf("PORT=%q debería dar error", p)
		}
	}
}

func TestNeonExigeVerifyFull(t *testing.T) {
	base := "postgres://u:p@ep-cool-123.us-east-2.aws.neon.tech/neondb"
	for url, debeFallar := range map[string]bool{
		base:                                       true,
		base + "?sslmode=require":                  true,
		base + "?sslmode=verify-full":              false,
		"postgres://u:p@localhost/db":              false,
		"postgres://u:p@db:5432/x?sslmode=disable": false,
	} {
		fijar(t, url, "8080")
		_, err := Load()
		if (err != nil) != debeFallar {
			t.Errorf("DB_URL=%q: error=%v, debeFallar=%v", url, err, debeFallar)
		}
	}
}

func TestElErrorNoFiltraLaContraseña(t *testing.T) {
	fijar(t, "postgres://u:SECRETO@ep-x.neon.tech/db", "8080")
	_, err := Load()
	if err == nil || contiene(err.Error(), "SECRETO") {
		t.Errorf("el mensaje de error no debe incluir credenciales: %v", err)
	}
}

func contiene(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
