run-be:
	go run cmd/api/main.go
migrate-status:
	goose -dir migrations postgres "host=localhost user=user_default database=koperasi port=4432 sslmode=disable password=password" status
migrate-all:
	goose -dir migrations postgres "host=localhost user=user_default database=koperasi port=4432 sslmode=disable password=password" up
migrate-one:
	goose -dir migrations postgres "host=localhost user=user_default database=koperasi port=4432 sslmode=disable password=password" up-by-one 
migrate-down:
	goose -dir migrations postgres "host=localhost user=user_default database=koperasi port=4432 sslmode=disable password=password" down 

migrate-neon-status:
	goose -dir migrations postgres "host=ep-snowy-bread-ao387dxt.c-2.ap-southeast-1.aws.neon.tech user=neondb_owner database=koperasi port=5432 sslmode=require password=npg_FJOkgRYa4qW9" status
migrate-neon-all:
	goose -dir migrations postgres "host=ep-snowy-bread-ao387dxt.c-2.ap-southeast-1.aws.neon.tech user=neondb_owner database=koperasi port=5432 sslmode=require password=npg_FJOkgRYa4qW9" up
migrate-neon-one:
	goose -dir migrations postgres "host=ep-snowy-bread-ao387dxt.c-2.ap-southeast-1.aws.neon.tech user=neondb_owner database=koperasi port=5432 sslmode=require password=npg_FJOkgRYa4qW9" up-by-one 
migrate-neon-down:
	goose -dir migrations postgres "host=ep-snowy-bread-ao387dxt.c-2.ap-southeast-1.aws.neon.tech user=neondb_owner database=koperasi port=5432 sslmode=require password=npg_FJOkgRYa4qW9" down 
