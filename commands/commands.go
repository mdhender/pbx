package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&Invite{},
	&Purge{},
	&Backup{},
	&VerifyBackup{},
	&Restore{},
}
