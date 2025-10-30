.PHONY: start-containers stop-containers

start-containers:
	docker run -p 9001:80 kennethreitz/httpbin
	docker run -p 9002:80 kennethreitz/httpbin
	docker run -p 9003:80 kennethreitz/httpbin
