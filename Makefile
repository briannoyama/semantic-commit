install: build-commit-msg build-post-commit
	cp "commit-msg" ".git/hooks/commit-msg"
	cp "post-commit" ".git/hooks/post-commit"

build-commit-msg:
	go build -o "commit-msg" "./commitmsg"

build-post-commit:
	go build -o "post-commit" "./postcommit"
