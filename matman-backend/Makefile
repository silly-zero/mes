#goctl api go -api app/material/api/material.api -dir app/material/api -style gozero --home template
#goctl api go -api app/user/api/user.api -dir app/user/api -style gozero --home template
#goctl model mysql ddl -src="app/material/schema/sql/000002_bom.up.sql" -dir="app/material/data/model"
#goctl model mysql ddl -src="app/material/schema/sql/000001_materials.up.sql" -dir="app/material/data/model"
#goctl api go -api app/production/api/production.api -dir app/production/api -style gozero --home template

#mkdir -p app/production/data/model
#goctl model mysql ddl -src app/production/schema/sql/000001_tasks.up.sql -dir app/production/data/model --home template

gen-docs:
	@echo "Generating Swagger Docs..."
	@mkdir -p docs
	goctl api swagger -api app/user/api/user.api -dir docs --filename user-api
	goctl api swagger -api app/material/api/material.api -dir docs --filename material-api
	goctl api swagger -api app/production/api/production.api -dir docs --filename production-api
	goctl api swagger -api app/production/api/production.api -dir docs --filename production-api
	@echo "Swagger Docs generated in /docs"

.PHONY: gen-docs