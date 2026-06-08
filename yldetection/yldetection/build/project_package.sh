#!/bin/bash



# 判断传递的参数数量是否足够
# 操作类型(clean app) 项目名 版本号
if [ $# -lt 3 ]; then
	echo "not enough parameters"
	exit -1
fi



# 项目名
project=$2
# 版本号
version=$3
desName=$4
# 构建动态库的路径
desLIB=../etc/lib/$4
#echo "dep in " ${des}
# 启动级别
startLevel=980
# 安装路径
installPath="/home/xmrbi/"



# 执行文件
prjFile="${project}"
# 启动脚本
prjStartFile="S${startLevel}_${project}.sh"
# 守护进程文件
prjDaemonFile="redo_${project}.sh"
# 输出的json文件
# prjJsonFile="output.json"
prjJsonFile="mainfest.json"

#目录路径
targetPath="./${project}_${version}_package_${desName}/"
targetPathPrj="${targetPath}${project}/"
targetPathPrjEtcShell="${targetPathPrj}etc/shell/"
targetPathPrjEtcModel="${targetPathPrj}etc/model/"
targetPathPrjEtcLib="${targetPathPrj}etc/lib/"
targetPathPrjEtcFile="${targetPathPrj}etc/"

# 判断对应操作
if [ "$1" == "clean" ]; then
	echo "------ clean operation ------"
	echo "rm -rf ${targetPath}"
	rm -rf ${targetPath}
	exit 0
elif [ "$1" == "app" ]; then
	echo "------ app operation ------"
else
	echo "------ unknown operation ------"
	exit -1
fi



###############################################################################

# 判断文件存在

if [ ! -n "${prjFile}" ]; then
	echo "error: prjFile is empty !!!"
	exit -1
fi




###############################################################################

# 生成目录

if [ ! -d "${targetPath}" ]; then
	mkdir ${targetPath}
else
	rm -rf ${targetPath} # 删除旧安装包
	mkdir ${targetPath}
fi

if [ ! -d "${targetPathPrj}" ]; then
	mkdir ${targetPathPrj}
fi

if [ ! -d "${targetPathPrjEtcShell}" ]; then
	mkdir -p ${targetPathPrjEtcShell}
fi

if [ ! -d "${targetPathPrjEtcModel}" ]; then
	mkdir -p ${targetPathPrjEtcModel}
fi

if [ ! -d "${targetPathPrjEtcLib}" ]; then
	mkdir -p ${targetPathPrjEtcLib}
fi


###############################################################################


cat > "${targetPathPrj}/${prjJsonFile}" << EOF
{
	"version": "${version}",
	"name": "b-ais",
	"platform": "${desName}",
	"os": "linux",
	"code": "${project}"
}
EOF


###############################################################################
#动态库拷贝
cp ${desLIB}/../../../etc/bank/snpack/gdo/gall/lib/*.so* ${targetPathPrjEtcLib}
cp ${desLIB}/../../../etc/bank/snpack/gdo/gvideo/videoedgsdk/lib/*.so* ${targetPathPrjEtcLib}
cp ${desLIB}/../../../etc/bank/snpack/zlmedia/lib/*.so* ${targetPathPrjEtcLib}

# 文件移动
mv ${prjFile} ${targetPathPrj}			# 执行文件

cp -rf ${desLIB}/../../../dist ${targetPathPrj} #web文件
cp -rf ${desLIB}/../../../conf ${targetPathPrj} #conf文件

if [ ! -d "${targetPathPrjEtcModel}/mubiao" ]; then
	mkdir -p ${targetPathPrjEtcModel}/mubiao
fi
# cp ${desLIB}/../../../etc/bank/mubiao/*.trtmodel ${targetPathPrjEtcModel}/mubiao
# 只上传几个必要的识别
cp ${desLIB}/../../../etc/bank/mubiao/yolov8l_RDD2022.transd.onnx ${targetPathPrjEtcModel}/mubiao
cp ${desLIB}/../../../etc/bank/mubiao/qat_0.8527_yolov9-c-metro-converted.INT8.transd.onnx ${targetPathPrjEtcModel}/mubiao
cp ${desLIB}/../../../etc/bank/mubiao/yolov8m.transd.onnx ${targetPathPrjEtcModel}/mubiao

cp ${desLIB}/../../../etc/bank/mubiao/*.json ${targetPathPrjEtcModel}/mubiao

if [ ! -d "${targetPathPrjEtcModel}/clpr" ]; then
	mkdir -p ${targetPathPrjEtcModel}/clpr
fi
cp ${desLIB}/../../../etc/bank/clpr/*.onnx ${targetPathPrjEtcModel}/clpr

if [ ! -d "${targetPathPrjEtcModel}/attr" ]; then
	mkdir -p ${targetPathPrjEtcModel}/attr
fi
cp ${desLIB}/../../../etc/bank/attr/*.onnx ${targetPathPrjEtcModel}/attr
cp ${desLIB}/../../../etc/bank/attr/*.json ${targetPathPrjEtcModel}/attr


if [ ! -d "${targetPathPrjEtcModel}/metro_attr" ]; then
	mkdir -p ${targetPathPrjEtcModel}/metro_attr
fi
cp ${desLIB}/../../../etc/bank/metro_attr/*.onnx ${targetPathPrjEtcModel}/metro_attr
cp ${desLIB}/../../../etc/bank/metro_attr/*.json ${targetPathPrjEtcModel}/metro_attr

cp ${desLIB}/../../../etc/shell/upload.sh ${targetPath}       # 升级脚本
cp ${desLIB}/../../../etc/shell/upmat.sh ${targetPath}       # 升级后脚本

cp ${desLIB}/../../../etc/*.db ${targetPathPrjEtcFile} #etc文件夹

cp -rf ${desLIB}/../../../etc/stt ${targetPathPrjEtcFile} #etc文件夹,字库

# cp ${desLIB}/../../../etc/shell/S980_yldetection ${targetPathPrjEtcShell}       # 启动脚本
cp ${desLIB}/../../../etc/shell/rc.local ${targetPathPrjEtcShell}       # 启动脚本
cp ${desLIB}/../../../etc/shell/upload.sh ${targetPathPrjEtcShell}       # 升级脚本
cp ${desLIB}/../../../etc/shell/upmat.sh ${targetPathPrjEtcShell}       # 升级后脚本
cp ${desLIB}/../../../etc/shell/wireinit.sh ${targetPathPrjEtcShell}       # 无线模块脚本
cp ${desLIB}/../../../etc/shell/rebootec20.sh ${targetPathPrjEtcShell}       # 重启无线模块脚本
cp ${desLIB}/../../../etc/shell/deamon.sh ${targetPathPrjEtcShell}       # 守护进程脚本
chmod 777 ${targetPathPrjEtcShell}/* 
###############################################################################

#打包
cd ${targetPath}
# tar --warning=no-file-changed -cvf ${project}.tar ${project}
tar --warning=no-file-changed -cvzf ${project}.tar.gz ${project}
rm -rf ${project}
cd ..

###############################################################################
