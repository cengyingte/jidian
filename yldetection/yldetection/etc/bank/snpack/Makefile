
.PHONY : all app clean

all : clean app run

app : 
	CC=gcc-9 CXX=g++-9 go build -o snpack
run : 
	./snpack
clean :
	rm -rf snpack