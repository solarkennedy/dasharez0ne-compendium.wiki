data.json:
	go run cmd/process-dasharez0ne/*

deploy: data.json
	mv data.json ../dasharez0ne-compendium/resources/data.json
	make -C ../dasharez0ne-compendium deploy

update:
	make mirror
	./seed-wiki.sh
