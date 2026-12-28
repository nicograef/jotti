package seed

// AllowSeedEnv opts in to the seed subcommand, which ships in the production binary.
// Without it an accidental `jotti seed` would write demo data (public passwords, fake-TSE events) into a real installation.
const AllowSeedEnv = "JOTTI_ALLOW_SEED"

func AllowedByEnv(getenv func(string) string) bool {
	return getenv(AllowSeedEnv) == "1"
}
