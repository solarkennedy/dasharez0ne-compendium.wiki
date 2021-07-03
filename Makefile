dasharez0ne.tweets.json:
	twitter-archive -noat -nort @dasharez0ne >> $@
	sort -r -k 3 -t , -o dasharez0ne.tweets.json dasharez0ne.tweets.json

update-tweets: dasharez0ne.tweets.json
	twitter-archive -noat -nort -a dasharez0ne.tweets.json
	sort -k 3 -t , -o dasharez0ne.tweets.json dasharez0ne.tweets.json

mirror: dasharez0ne.tweets.json
	jq . dasharez0ne.tweets.json | jq . | grep media_url\" | sort | cut -f 4 -d '"' | uniq > archive/media_urls.txt
	cd archive && wget --mirror -i media_urls.txt

export:
	./export.sh
	mv data.json ../dasharez0ne-compendium/resources/data.json

deploy: export
	make -C ../dasharez0ne-compendium deploy

update:
	make update-tweets
	make mirror
	./seed-wiki.sh
