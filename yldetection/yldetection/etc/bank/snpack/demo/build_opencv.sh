#!/bin/bash

# git clone https://github.com/opencv/opencv/
# git clone https://github.com/opencv/opencv_contrib

sudo apt-get update

sudo apt-get install -y \
    build-essential \
    pkg-config \
    libgtk2.0-dev \
    libavcodec-dev \
    libavformat-dev \
    libswscale-dev \
    libv4l-dev \
    libxvidcore-dev \
    libx264-dev \
    libjpeg-dev \
    libtiff5-dev \
    libvtk7-dev

# 设置工作目录
BASE_DIR=$(pwd)
OPENCV_DIR="${BASE_DIR}/opencv"
# INSTALL_DIR="${OPENCV_DIR}/install"
INSTALL_DIR="/usr"
BUILD_DIR="${OPENCV_DIR}/build"
CONTRIB_DIR="${BASE_DIR}/opencv_contrib"

# BASE_DIR=$(pwd)
# OPENCV_DIR="${BASE_DIR}/opencv-4.10.0"
# # INSTALL_DIR="${OPENCV_DIR}/install"
# INSTALL_DIR="/usr"
# BUILD_DIR="${OPENCV_DIR}/build"
# CONTRIB_DIR="${BASE_DIR}/opencv_contrib-4.10.0"


# 创建安装和构建目录
mkdir -p "${INSTALL_DIR}"
mkdir -p "${BUILD_DIR}"

# 进入构建目录
cd "${BUILD_DIR}"

# 运行 CMake
cmake \
-D CMAKE_BUILD_TYPE=RELEASE \
-D CMAKE_INSTALL_PREFIX="${INSTALL_DIR}" \
-D OPENCV_EXTRA_MODULES_PATH="${CONTRIB_DIR}/modules" \
-D WITH_LIBV4L=ON \
-D WITH_EIGEN=ON \
-D WITH_TBB=ON \
-D WITH_OPENMP=ON \
-D WITH_OPENCL=ON \
-D ENABLE_CXX11=ON \
-D OPENCV_ENABLE_NONFREE=ON \
-D OPENCV_GENERATE_PKGCONFIG=YES \
-D ENABLE_PRECOMPILED_HEADERS=OFF \
"${OPENCV_DIR}"  # 确保CMake指向正确的源代码目录

# cmake \
# -D CMAKE_BUILD_TYPE=RELEASE \
# -D CMAKE_INSTALL_PREFIX="${INSTALL_DIR}" \
# -D OPENCV_EXTRA_MODULES_PATH="${CONTRIB_DIR}/modules" \
# -D WITH_LIBV4L=ON \
# -D WITH_EIGEN=ON \
# -D WITH_TBB=ON \
# -D WITH_OPENMP=ON \
# -D WITH_OPENCL=ON \
# -D WITH_OPENGL=ON \
# -D ENABLE_CXX11=ON \
# -D WITH_FFMPEG=ON \
# -D FFMPEG_INCLUDE_DIR="/usr/include" \
# -D FFMPEG_LIBRARIES="/usr/lib/libavcodec.so;/usr/lib/libavformat.so;/usr/lib/libavutil.so" \
# -D OPENCV_ENABLE_NONFREE=ON \
# -D OPENCV_GENERATE_PKGCONFIG=YES \
# -D ENABLE_PRECOMPILED_HEADERS=OFF \
# "${OPENCV_DIR}"  # 确保CMake指向正确的源代码目录

make -j7
