#include "stdio.h"
#include "string.h"
#include <memory>
#include <string>
#include <vector>
#include <mutex>
#include <map>
#include <iostream>
#include <utility>
#include <sys/time.h>
#include "json.hpp"
#include "./solution.hpp"

#include "gmubiaojiance.h"

static int piplecount = 0;
static std::mutex m;
static std::map<int, std::shared_ptr<xinfers::Solution>> mp;

gmubiaojiance_s *c_gmubiaojiance_New(char *detPath, int use_tracker)
{
    gmubiaojiance_s *l = new gmubiaojiance_s;

	std::string det_name;
	det_name.append(detPath);

	l->index = 0;
	m.lock();
	piplecount++;
	l->index = piplecount;
	m.unlock();
	auto pipeline = xinfers::create_solution(det_name);
	m.lock();
	mp[l->index] = pipeline;
	m.unlock();

    return l;
}


void c_gmubiaojiance_Close(gmubiaojiance_s *l)
{
	if ( l == NULL )
	{
		return;
	}
	if (l->index != 0)
	{
		m.lock();
		auto p = mp.find(l->index);
		auto pipeline = p->second;
		pipeline = NULL;
		mp.erase(p->first);
		m.unlock();
		l->index = 0;
	}
	
	// auto pipeline = std::shared_ptr<WarehouseV2::Solution>(l->ptr);

	delete l;
}


int c_gmubiaojiance_Detect(gmubiaojiance_s *l, void* srcImg, int cameraId, int deivceId, int w, int h, char *outdata, int *outlen, int maxlen, int slice)
{
	if ( l == NULL )
	{
		return -1;
	}
	// printf("111\n");

	m.lock();
	auto p = mp.find(l->index);
	m.unlock();

	// printf("222\n");
	
	// auto data = (char *)(srcImg);
	// printf("%02x\n", data[0]);
	// return 0;

	auto pipeline = p->second;
	// auto det = pipeline->commit(srcImg, w, h, cameraId);
	// if (deivceId == 0)
	// {
	// 	deivceId = 1;
	// }
	// printf("333\n");
	// detection::Image infer_image(srcImg->data, srcImg->cols, srcImg->rows, deivceId);
	// xinfers::Image infer_image(srcImg, w, h, deivceId);
	// xinfers::Image infer_image(srcImg, w, h, deivceId, cameraId);
	xinfers::Image infer_image(srcImg, w, h, cameraId, deivceId);
	// infer_image.camera_id = cameraId;
	// printf("444\n");
	std::string det;
	if (slice == 1)
	{
		// det = pipeline->commit(infer_image, 640, 640, 0.2, 0.2);
		det = pipeline->commit(infer_image, 640, 640, 0.6, 0.6);
	}
	else
	{
		det = pipeline->commit(infer_image);
	}
	// printf("555\n");
	//printf("%s\n", det.c_str());
	// nlohmann::json jsids;
    // for (auto cardata:det){

    //     nlohmann::json js;
    //     js["id"] = int(cardata.id);
	// 	js["classID"] = int(cardata.class_label);
	// 	js["box"] = { cardata.left, cardata.top, cardata.right, cardata.bottom};
	// 	js["score"] = cardata.confidence;
    //     jsids.push_back(js);
    //     js.clear();
    // }

    // nlohmann::json jstotal; // size=3
    // jstotal["num"] = jsids.size();
    // jstotal["targetInfo"] = jsids;
    // std::string jstr_res = jstotal.dump();
	// int jstr_res_len = jstr_res.size();
    // if (jstr_res_len != 0 && (jstr_res_len) <= maxlen)
    // {
    //     memcpy(outdata, jstr_res.c_str(), jstr_res_len);
	// 	*outlen = jstr_res_len;
    // }

	int det_len = det.size();
    if (det_len != 0 && (det_len) <= maxlen)
    {
        memcpy(outdata, det.c_str(), det_len);
		*outlen = det_len;
    }
	return 0;
}