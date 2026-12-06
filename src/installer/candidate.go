package installer

type installation interface {
	doInstall(binPath string) error
}
