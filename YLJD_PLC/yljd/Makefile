
# CC = /usr/local/arm/arm-2014.05/bin/arm-none-linux-gnueabi-
#
#CC = /usr/local/arm/gcc-arm-8.2-2018.08-x86_64-arm-linux-gnueabihf/bin/arm-linux-gnueabihf-
CCA7 = /usr/local/arm/gcc-linaro-5.5.0-2017.10-x86_64_arm-linux-gnueabihf/bin/arm-linux-gnueabihf-
CCJJJ = /usr/local/arm/gcc-arm-8.3-2019.03-x86_64-arm-linux-gnueabihf/bin/arm-linux-gnueabihf-
CC_Que = /usr/local/arm/owtoolchain/linux64/bin/arm-openwrt-linux-
CC_MTK = /usr/local/arm/OpenWrt-SDK-15.05-ramips-mt7621_gcc-4.8-linaro_uClibc-0.9.33.2.Linux-x86_64/staging_dir/toolchain-mipsel_1004kc+dsp_gcc-4.8-linaro_uClibc-0.9.33.2/bin/mipsel-openwrt-linux-
.PHONY : all app clean example a7 packbin

#staging dir
MTK_STAGING_DIR = /usr/local/arm/OpenWrt-SDK-15.05-ramips-mt7621_gcc-4.8-linaro_uClibc-0.9.33.2.Linux-x86_64/staging_dir/

# all : clean app packbin
# all : clean a7 packbin
# all : clean que packbin
all : clean mtk packbin

app : 
	bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CC)gcc -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
	#bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CC) -be CXX=$(CXX) -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
a7 : 
	cp etc/shell/deam_a7.sh etc/shell/deam.sh
	bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CCA7)gcc -be CXX=$(CCA7)g++ -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
que : 
	cp etc/shell/deam_ec200.sh etc/shell/deam.sh
	bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CC_Que)gcc -be CXX=$(CC_Que)g++ -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
mtk : 
	cp etc/shell/deam_ec200.sh etc/shell/deam.sh
#	STAGING_DIR=$(MTK_STAGING_DIR) bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CC_MTK)gcc -be CXX=$(CC_MTK)g++ -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=arm
	STAGING_DIR=$(MTK_STAGING_DIR) bee pack -ba="-ldflags "-s" -ldflags "-w"" -be CC=$(CC_MTK)gcc -be CXX=$(CC_MTK)g++ -be CGO_ENABLED=1 -be GOOS=linux -be GOARCH=mipsle -be GOMIPS=softfloat
example :
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CC)gcc CXX=$(CC)g++ go build -ldflags="-w -s"
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CC) CXX=$(CXX) go build -ldflags="-w -s"
#	cd ./internal/devdrv/plcdrv/dlt645/example && CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CCA7)gcc CXX=$(CCA7)g++ go build -ldflags="-w -s"
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CCA7)gcc CXX=$(CCA7)g++ go build -ldflags="-w -s" && upx yljd
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CC_Que)gcc CXX=$(CC_Que)g++ go build -ldflags="-w -s" && upx yljd
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CCA7)gcc CXX=$(CCA7)g++ go build
#	cd etc/example && CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CCA7)gcc CXX=$(CCA7)g++ go build -ldflags="-w -s" && upx example
#	GOOS=linux GOARCH=arm go build -ldflags="-w -s" && upx yljd
#	CGO_ENABLED="1" GOOS=linux GOARCH=arm CC=$(CC_Que)gcc CXX=$(CC_Que)g++ go build -ldflags="-w -s"
	STAGING_DIR=$(MTK_STAGING_DIR) GOOS=linux GOARCH=mipsle GOMIPS=softfloat CC=$(CC_MTK)gcc CXX=$(CC_MTK)g++ CGO_ENABLED=1 CGO_LDFLAGS="-ldl" go build -ldflags="-w -s"
packbin:
	mv yljd.tar.gz ../output
	cp etc/shell/install.sh ../output
clean :
#   rm -rf ../output/*
