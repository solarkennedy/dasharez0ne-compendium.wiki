data.json:
	go run cmd/process-dasharez0ne/*

mirror: dasharez0ne.tweets.json
	jq . dasharez0ne.tweets.json | jq . | grep media_url\" | sort | cut -f 4 -d '"' | uniq > archive/media_urls.txt
	cd archive && ../mirror.sh media_urls.txt

deploy: data.json
	mv data.json ../dasharez0ne-compendium/resources/data.json
	make -C ../dasharez0ne-compendium deploy

update:
	make mirror
	./seed-wiki.sh
