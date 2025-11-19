migrate-create:
	migrate create -ext sql -dir ./migrations -seq $(name) 
	# make migrate-create name=create_roles_tables

run:
	go run .

migrate:
	docker compose up migrate