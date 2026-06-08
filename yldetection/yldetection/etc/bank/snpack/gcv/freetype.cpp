
#ifndef _WIN32  // Exclude compiling on Windows platforms

#include "freetype.h"

FreeType2 FreeType2_CreateFreeType2() {
    return new cv::Ptr<cv::freetype::FreeType2>(cv::freetype::createFreeType2());
}

void FreeType2_Close(FreeType2 f) {
    delete f;
}

void FreeType2_LoadFontData(FreeType2 f, const char *fontFileName, int id) {
    (*f)->loadFontData(fontFileName, id);
}

void FreeType2_SetSplitNumber(FreeType2 f, int num) {
    (*f)->setSplitNumber(num);
}

void FreeType2_PutText(FreeType2 f, GMat img, const char *text, Point org,
                       int fontHeight, Scalar color,
                       int thickness, int line_type, bool bottomLeftOrigin) {
    cv::Point pt(org.x, org.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    (*f)->putText(*img, text, pt, fontHeight, c, thickness, line_type, bottomLeftOrigin);
}

Size FreeType2_GetTextSize(FreeType2 f, const char *text,
                           int fontHeight, int thickness, int *baseLine) {
    cv::Size sz = (*f)->getTextSize(text, fontHeight, thickness, baseLine);
    return Size{sz.width, sz.height};
}

float compute_ssim(GMat image1, GMat image2){
	int kernel_size = 11;
	double C1 = 6.5025;
	double C2 = 58.5225;

	cv::Mat img1_gray;
	cv::Mat img2_gray;
	if (image1->channels() == 4)
	{
		// 图像包含alpha通道，分离BGR和alpha通道
        cv::Mat bgr_img1;
        cv::cvtColor(*image1, bgr_img1, cv::COLOR_BGRA2BGR);
        // 转换为灰度图像
        cv::cvtColor(bgr_img1, img1_gray, cv::COLOR_BGR2GRAY);
	}
	else
	{
        // 转换为灰度图像
        cv::cvtColor(*image1, img1_gray, cv::COLOR_BGR2GRAY);
	}
	if (image2->channels() == 4)
	{
		// 图像包含alpha通道，分离BGR和alpha通道
        cv::Mat bgr_img2;
        cv::cvtColor(*image2, bgr_img2, cv::COLOR_BGRA2BGR);
        // 转换为灰度图像
        cv::cvtColor(bgr_img2, img2_gray, cv::COLOR_BGR2GRAY);
	}
	else
	{
        // 转换为灰度图像
        cv::cvtColor(*image2, img2_gray, cv::COLOR_BGR2GRAY);
	}

	cv::Mat img1_f, img2_f;
	img1_gray.convertTo(img1_f, CV_32F);
	img2_gray.convertTo(img2_f, CV_32F);
	cv::Mat tmp;

	/* Perform mean filtering on image using boxfilter */
	cv::Mat img1_avg, img2_avg;
	cv::boxFilter(img1_f, img1_avg, -1, cv::Size(kernel_size, kernel_size), cv::Point(-1, -1), true, cv::BORDER_DEFAULT);
	cv::boxFilter(img2_f, img2_avg, -1, cv::Size(kernel_size, kernel_size), cv::Point(-1, -1), true, cv::BORDER_DEFAULT);
	cv::Mat img1_avg_sqr = img1_avg.mul(img1_avg);
	cv::Mat img2_avg_sqr = img2_avg.mul(img2_avg);

	/* Calculate variance map */
	cv::Mat img1_1 = img1_f.mul(img1_f);
	cv::Mat img2_2 = img2_f.mul(img2_f);
	cv::boxFilter(img1_1, tmp, -1, cv::Size(kernel_size, kernel_size), cv::Point(-1, -1), true, cv::BORDER_DEFAULT);
	cv::Mat img1_var = tmp - img1_avg_sqr;
	cv::boxFilter(img2_2, tmp, -1, cv::Size(kernel_size, kernel_size), cv::Point(-1, -1), true, cv::BORDER_DEFAULT);
	cv::Mat img2_var = tmp - img2_avg_sqr;

	/* Calculate covariance map */
	cv::Mat src_mul = img1_f.mul(img2_f);
	cv::Mat avg_mul = img1_avg.mul(img2_avg);
	cv::boxFilter(src_mul, tmp, -1, cv::Size(kernel_size, kernel_size), cv::Point(-1, -1), true, cv::BORDER_DEFAULT);
	cv::Mat covariance = tmp - avg_mul;

	auto num = ((2 * avg_mul + C1).mul(2 * covariance + C2));
	auto den = ((img1_avg_sqr + img2_avg_sqr + C1).mul(img1_var + img2_var + C2));

	cv::Mat ssim_map;
	cv::divide(num, den, ssim_map);

	cv::Scalar mean_val = cv::mean(ssim_map);
	float mssim = (float)mean_val.val[0];

	return mssim;
}

#endif // _WIN32