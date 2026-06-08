p=	#platform


AppName = yldetection
AppVersion = 00.02.58
#AppPlatform =
DES = 
DARCH = arm64

# 编译器
ifeq "$(p)" "0"
	DES = orinnx
	CC = 
else ifeq "$(p)" "1"
	DES = rk3588s
	CC = 
else ifeq "$(p)" "2"
	DES = t4amd64
	CC = 
	DARCH = amd64
else ifeq "$(p)" "3"
	DES = a100amd64
	CC = 
	DARCH = amd64	
endif


.PHONY : all app clean

all : clean app

app : 
	cp $(CURDIR)/etc/bank/snpack/zlmedia/lib/$(DES)/*.so $(CURDIR)/etc/bank/snpack/zlmedia/lib/
	cp -rf $(CURDIR)/etc/bank/snpack/gdo/gall/lib/$(DES)/*.so $(CURDIR)/etc/bank/snpack/gdo/gall/lib/
#	cp $(CURDIR)/etc/bank/snpack/gdo/gall/lib/$(DES)/gmubiaojiance.go.bk $(CURDIR)/etc/bank/snpack/gdo/gall/gmubiaojiance/gmubiaojiance.go
	cp $(CURDIR)/etc/bank/snpack/gdo/gvideo/videoedgsdk/lib/$(DES)/* $(CURDIR)/etc/bank/snpack/gdo/gvideo/videoedgsdk/lib/
#   CC=$(CC)gcc CXX=$(CC)g++  CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -ldflags="-v -w -s -X 'main.AppName=${AppName}' -X 'main.AppVersion=${AppVersion}' -X 'main.AppPlatform=${AppPlatform}_${AppVersion}' -X 'main.DES=${DES}' " -o ${AppName}
#   CC=$(CC)gcc CXX=$(CC)g++  CGO_ENABLED=1 GOOS=linux GOARCH=$(DARCH) go build -ldflags="-v -w -s -X 'main.AppName=${AppName}' -X 'main.AppVersion=${AppVersion}' -X 'main.AppPlatform=${AppPlatform}_${AppVersion}' -X 'main.DES=${DES}' " -o ${AppName}
	CC=$(CC)gcc CXX=$(CC)g++  CGO_ENABLED=1 GOOS=linux GOARCH=$(DARCH) go build -tags ${DES} -ldflags="-v -w -s -X 'main.AppName=${AppName}' -X 'main.AppVersion=${AppVersion}' -X 'main.AppPlatform=${DES}_${AppVersion}' -X 'main.DES=${DES}' " -o ${AppName}
	upx $(AppName)
	cp $(AppName) ./build/
	cd ./build && chmod 777 project_package.sh && ./project_package.sh app $(AppName) $(AppVersion) ${DES}
clean :
	rm -rf ${AppName}
	cd ./build && chmod 777 project_package.sh && ./project_package.sh clean $(AppName) $(AppVersion) ${DES}
