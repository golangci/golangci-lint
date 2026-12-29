//golangcitest:args -Eerrname
//golangcitest:config_path testdata/errname_local.yml
package testdata

func localErrors(err error) error {
	errRead := err
	readErr := errRead // want "\\Qthe local error name `readErr` should match the pattern `^err\\p{Lu}.*$` (check the config)\\E"
	return readErr
}
