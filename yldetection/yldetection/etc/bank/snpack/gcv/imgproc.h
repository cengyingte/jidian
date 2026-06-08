#ifndef _OPENCV3_IMGPROC_H_
#define _OPENCV3_IMGPROC_H_

#include <stdbool.h>

#ifdef __cplusplus
#include <opencv2/opencv.hpp>
extern "C" {
#endif

#ifdef __cplusplus
typedef cv::Ptr<cv::CLAHE>* CLAHE;
#else
typedef void* CLAHE;
#endif

#include "core.h"

double ArcLength(Contour curve, bool is_closed);
Contour ApproxPolyDP(Contour curve, double epsilon, bool closed);
void CvtColor(GMat src, GMat dst, int code);
void EqualizeHist(GMat src, GMat dst);
void CalcHist(struct Mats mats, IntVector chans, GMat mask, GMat hist, IntVector sz, FloatVector rng, bool acc);
void CalcBackProject(struct Mats mats, IntVector chans, GMat hist, GMat backProject, FloatVector rng, bool uniform);
double CompareHist(GMat hist1, GMat hist2, int method);
void ConvexHull(Contour points, GMat hull, bool clockwise, bool returnPoints);
void ConvexityDefects(Contour points, GMat hull, GMat result);
void BilateralFilter(GMat src, GMat dst, int d, double sc, double ss);
void Blur(GMat src, GMat dst, Size ps);
void BoxFilter(GMat src, GMat dst, int ddepth, Size ps);
void SqBoxFilter(GMat src, GMat dst, int ddepth, Size ps);
void Dilate(GMat src, GMat dst, GMat kernel);
void DistanceTransform(GMat src, GMat dst, GMat labels, int distanceType, int maskSize, int labelType);
void Erode(GMat src, GMat dst, GMat kernel);
void ErodeWithParams(GMat src, GMat dst, GMat kernel, Point anchor, int iterations, int borderType);
void MatchTemplate(GMat image, GMat templ, GMat result, int method, GMat mask);
struct Moment Moments(GMat src, bool binaryImage);
void PyrDown(GMat src, GMat dst, Size dstsize, int borderType);
void PyrUp(GMat src, GMat dst, Size dstsize, int borderType);
struct Rect BoundingRect(Contour con);
void BoxPoints(RotatedRect rect, GMat boxPts);
double ContourArea(Contour con);
struct RotatedRect MinAreaRect(Points points);
struct RotatedRect FitEllipse(Points points);
void MinEnclosingCircle(Points points, Point2f* center, float* radius);
struct Contours FindContours(GMat src, int mode, int method);
int ConnectedComponents(GMat src, GMat dst, int connectivity, int ltype, int ccltype);
int ConnectedComponentsWithStats(GMat src, GMat labels, GMat stats, GMat centroids, int connectivity, int ltype, int ccltype);

void GaussianBlur(GMat src, GMat dst, Size ps, double sX, double sY, int bt);
GMat GetGaussianKernel(int ksize, double sigma, int ktype);
void Laplacian(GMat src, GMat dst, int dDepth, int kSize, double scale, double delta, int borderType);
void Scharr(GMat src, GMat dst, int dDepth, int dx, int dy, double scale, double delta,
            int borderType);
GMat GetStructuringElement(int shape, Size ksize);
Scalar MorphologyDefaultBorderValue();
void MorphologyEx(GMat src, GMat dst, int op, GMat kernel);
void MorphologyExWithParams(GMat src, GMat dst, int op, GMat kernel, Point pt, int iterations, int borderType);
void MedianBlur(GMat src, GMat dst, int ksize);

void Canny(GMat src, GMat edges, double t1, double t2);
void CornerSubPix(GMat img, GMat corners, Size winSize, Size zeroZone, GTermCriteria criteria);
void GoodFeaturesToTrack(GMat img, GMat corners, int maxCorners, double quality, double minDist);
void GrabCut(GMat img, GMat mask, Rect rect, GMat bgdModel, GMat fgdModel, int iterCount, int mode);
void HoughCircles(GMat src, GMat circles, int method, double dp, double minDist);
void HoughCirclesWithParams(GMat src, GMat circles, int method, double dp, double minDist,
                            double param1, double param2, int minRadius, int maxRadius);
void HoughLines(GMat src, GMat lines, double rho, double theta, int threshold);
void HoughLinesP(GMat src, GMat lines, double rho, double theta, int threshold);
void HoughLinesPWithParams(GMat src, GMat lines, double rho, double theta, int threshold, double minLineLength, double maxLineGap);
void HoughLinesPointSet(GMat points, GMat lines, int lines_max, int threshold,
                        double min_rho, double  max_rho, double rho_step,
                        double min_theta, double max_theta, double theta_step);
void Integral(GMat src, GMat sum, GMat sqsum, GMat tilted);
double Threshold(GMat src, GMat dst, double thresh, double maxvalue, int typ);
void AdaptiveThreshold(GMat src, GMat dst, double maxValue, int adaptiveTyp, int typ, int blockSize,
                       double c);

void ArrowedLine(GMat img, Point pt1, Point pt2, Scalar color, int thickness);
void Circle(GMat img, Point center, int radius, Scalar color, int thickness);
void Ellipse(GMat img, Point center, Point axes, double angle, double
             startAngle, double endAngle, Scalar color, int thickness);
void Line(GMat img, Point pt1, Point pt2, Scalar color, int thickness);
void Rectangle(GMat img, Rect rect, Scalar color, int thickness);
void FillPoly(GMat img, Contours points, Scalar color);
void Polylines(GMat img, Contours points, bool isClosed, Scalar color, int thickness);
struct Size GetTextSize(const char* text, int fontFace, double fontScale, int thickness);
void PutText(GMat img, const char* text, Point org, int fontFace, double fontScale,
             Scalar color, int thickness);
void PutTextWithParams(GMat img, const char* text, Point org, int fontFace, double fontScale,
                         Scalar color, int thickness, int lineType, bool bottomLeftOrigin);
void Resize(GMat src, GMat dst, Size sz, double fx, double fy, int interp);
void GetRectSubPix(GMat src, Size patchSize, Point center, GMat dst);
GMat GetRotationMatrix2D(Point center, double angle, double scale);
void WarpAffine(GMat src, GMat dst, GMat rot_mat, Size dsize);
void WarpAffineWithParams(GMat src, GMat dst, GMat rot_mat, Size dsize, int flags, int borderMode,
                          Scalar borderValue);
void WarpPerspective(GMat src, GMat dst, GMat m, Size dsize);
void Watershed(GMat image, GMat markers);
void ApplyColorMap(GMat src, GMat dst, int colormap);
void ApplyCustomColorMap(GMat src, GMat dst, GMat colormap);
GMat GetPerspectiveTransform(Contour src, Contour dst);
GMat GetPerspectiveTransform2f(Contour2f src, Contour2f dst);
void DrawContours(GMat src, Contours contours, int contourIdx, Scalar color, int thickness);
void Sobel(GMat src, GMat dst, int ddepth, int dx, int dy, int ksize, double scale, double delta, int borderType);
void SpatialGradient(GMat src, GMat dx, GMat dy, int ksize, int borderType);
void Remap(GMat src, GMat dst, GMat map1, GMat map2, int interpolation, int borderMode, Scalar borderValue);
void Filter2D(GMat src, GMat dst, int ddepth, GMat kernel, Point anchor, double delta, int borderType);
void SepFilter2D(GMat src, GMat dst, int ddepth, GMat kernelX, GMat kernelY, Point anchor, double delta, int borderType);
void LogPolar(GMat src, GMat dst, Point center, double m, int flags);
void FitLine(Contour points, GMat line, int distType, double param, double reps, double aeps);
void LinearPolar(GMat src, GMat dst, Point center, double maxRadius, int flags);
bool ClipLine(Size imgSize, Point pt1, Point pt2);
CLAHE CLAHE_Create();
CLAHE CLAHE_CreateWithParams(double clipLimit, Size tileGridSize);
void CLAHE_Close(CLAHE c);
void CLAHE_Apply(CLAHE c, GMat src, GMat dst);
void InvertAffineTransform(GMat src, GMat dst);
Point2f PhaseCorrelate(GMat src1, GMat src2, GMat window, double* response);


double PointPolygonTest(GPointVector pts, Point pt, bool measureDist);

#ifdef __cplusplus
}
#endif

#endif //_OPENCV3_IMGPROC_H_
