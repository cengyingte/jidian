/*
* 文件：solution.hpp
* 描述：图像数据结构及解决方案接口定义
*/

#ifndef SOLUTION_HPP
#define SOLUTION_HPP
#include "memory"
#include "string"

namespace xinfers {

struct Image {
    const void *bgrptr = nullptr;  //!< BGR 格式图像数据指针
    int width = 0, height = 0;     //!< 图像宽度和高度

    int device_id = -1;  //!< -1 表示数据保存在 CPU 上，>=0 表示 GPU 的 id
    int camera_id = -1;
    Image()       = default;
    Image(const void *bgrptr, int width, int height, int device_id, int camera_id)
        : bgrptr(bgrptr), width(width), height(height), device_id(device_id), camera_id(camera_id) {}
};

class Solution {
public:
    virtual std::string commit(const Image &image) = 0;
    // 切片推理
    // - 当前采用 2x2 自动切片（训练时使用 2x2 模式）
    // - 后续支持自定义参数：slice_width, slice_height, overlap_width_ratio, overlap_height_ratio 等
    virtual std::string commit(const Image &image, int slice_width, int slice_height, float overlap_width_ratio,
                            float overlap_height_ratio) = 0;
};

/*!
* 输入参数为 JSON 序列化后的字符串，参数说明：
*
* - task_id: 任务编号
*   - 0～9: 基础模型
*       - 0 - 检测
*       - 1 - 车牌识别
*       - 2 - 关键点识别
*       - 3 - 人员结构化（属性识别）
*       - 4 - 实例分割
*       - ...
*   - 51 及以上: 具体解决方案（基础模型加后处理逻辑）
*       - 51 - 旁站机器人安全隐患
*       - 52 - 地铁优惠卡识别（可选参数 use_face_feature）
* - model_repository_or_path: 模型路径（若为目录，则自动选择目录下最新模型）
* - int8: 是否启用 INT8 模型（默认为 false，确保 Onnx 模型为 INT8 格式）
* - use_tracker: 跟踪模式
*   - 0（默认）：不启用跟踪
*   - 1：bytetrack 算法（适用于摄像头固定场景）
*   - 2：ucmctrack 算法（适用于摄像头移动场景）
* - device_id: 模型加载 GPU 的 id（默认 0）
*
* @param input_config JSON 配置字符串
*/
std::shared_ptr<Solution> create_solution(const std::string &input_config);

}  // namespace xinfers

#endif
