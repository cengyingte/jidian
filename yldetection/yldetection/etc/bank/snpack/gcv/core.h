#ifndef _OPENCV3_CORE_H_
#define _OPENCV3_CORE_H_

#include <stdint.h>
#include <stdbool.h>

// Wrapper for std::vector<string>
typedef struct CStrings {
    const char** strs;
    int length;
} CStrings;

typedef struct ByteArray {
    char* data;
    int length;
} ByteArray;

// Wrapper for std::vector<int>
typedef struct IntVector {
    int* val;
    int length;
} IntVector;

// Wrapper for std::vector<float>
typedef struct FloatVector {
    float* val;
    int length;
} FloatVector;

#ifdef __cplusplus
#include <opencv2/opencv.hpp>
extern "C" {
#endif

typedef struct RawData {
    int width;
    int height;
    struct ByteArray data;
} RawData;

// Wrapper for an individual cv::Point2f
typedef struct Point2f {
    float x;
    float y;
} Point2f;

// Wrapper for an individual cv::cvPoint
typedef struct Point {
    int x;
    int y;
} Point;

// Wrapper for the vector of Point structs aka std::vector<Point>
typedef struct Points {
    Point* points;
    int length;
} Points;

// Wrapper for the vector of Point2f structs aka std::vector<Point2f>
typedef struct Points2f {
    Point2f* points;
    int length;
} Points2f;

// Contour is alias for Points
typedef Points Contour;

// Contour2f is alias for Points2f
typedef Points2f Contour2f;

// Wrapper for the vector of Points vectors aka std::vector< std::vector<Point> >
typedef struct Contours {
    Contour* contours;
    int length;
} Contours;

// Wrapper for an individual cv::cvRect
typedef struct Rect {
    int x;
    int y;
    int width;
    int height;
} Rect;

// Wrapper for the vector of Rect struct aka std::vector<Rect>
typedef struct Rects {
    Rect* rects;
    int length;
} Rects;

// Wrapper for an individual cv::cvSize
typedef struct Size {
    int width;
    int height;
} Size;

// Wrapper for an individual cv::RotatedRect
typedef struct RotatedRect {
    Contour pts;
    Rect boundingRect;
    Point center;
    Size size;
    double angle;
} RotatedRect;

// Wrapper for an individual cv::cvScalar
typedef struct Scalar {
    double val1;
    double val2;
    double val3;
    double val4;
} Scalar;

// Wrapper for a individual cv::KeyPoint
typedef struct KeyPoint {
    double x;
    double y;
    double size;
    double angle;
    double response;
    int octave;
    int classID;
} KeyPoint;

// Wrapper for the vector of KeyPoint struct aka std::vector<KeyPoint>
typedef struct KeyPoints {
    KeyPoint* keypoints;
    int length;
} KeyPoints;

// Wrapper for SimpleBlobDetectorParams aka SimpleBlobDetector::Params
typedef struct SimpleBlobDetectorParams {
    unsigned char   blobColor;
    bool    filterByArea;
    bool    filterByCircularity;
    bool    filterByColor;
    bool    filterByConvexity;
    bool    filterByInertia;
    float   maxArea;
    float   maxCircularity;
    float   maxConvexity;
    float   maxInertiaRatio;
    float   maxThreshold;
    float   minArea;
    float   minCircularity;
    float   minConvexity;
    float   minDistBetweenBlobs;
    float   minInertiaRatio;
    size_t  minRepeatability;
    float   minThreshold;
    float   thresholdStep;
} SimpleBlobDetectorParams;

// Wrapper for an individual cv::DMatch
typedef struct DMatch {
    int queryIdx;
    int trainIdx;
    int imgIdx;
    float distance;
} DMatch;

// Wrapper for the vector of DMatch struct aka std::vector<DMatch>
typedef struct DMatches {
    DMatch* dmatches;
    int length;
} DMatches;

// Wrapper for the vector vector of DMatch struct aka std::vector<std::vector<DMatch>>
typedef struct MultiDMatches {
    DMatches* dmatches;
    int length;
} MultiDMatches;

// Wrapper for an individual cv::Moment
typedef struct Moment {
    double m00;
    double m10;
    double m01;
    double m20;
    double m11;
    double m02;
    double m30;
    double m21;
    double m12;
    double m03;

    double mu20;
    double mu11;
    double mu02;
    double mu30;
    double mu21;
    double mu12;
    double mu03;

    double nu20;
    double nu11;
    double nu02;
    double nu30;
    double nu21;
    double nu12;
    double nu03;
} Moment;

#ifdef __cplusplus
typedef cv::Mat* GMat;
typedef cv::TermCriteria* GTermCriteria;
typedef std::vector< cv::Point >* GPointVector;
#else
typedef void* GMat;
typedef void* GTermCriteria;
typedef void* GPointVector;
#endif

// Wrapper for the vector of GMat aka std::vector<Mat>
typedef struct Mats {
    GMat* mats;
    int length;
} Mats;

GMat Mats_get(struct Mats mats, int i);
struct DMatches MultiDMatches_get(struct MultiDMatches mds, int index);

struct ByteArray toByteArray(const char* buf, int len);
void ByteArray_Release(struct ByteArray buf);

void Contours_Close(struct Contours cs);
void KeyPoints_Close(struct KeyPoints ks);
void Rects_Close(struct Rects rs);
void Mats_Close(struct Mats mats);
void Point_Close(struct Point p);
void Points_Close(struct Points ps);
void DMatches_Close(struct DMatches ds);
void MultiDMatches_Close(struct MultiDMatches mds);

GMat Mat_New();
GMat Mat_NewWithSize(int rows, int cols, int type);
GMat Mat_NewFromScalar(const Scalar ar, int type);
GMat Mat_NewWithSizeFromScalar(const Scalar ar, int rows, int cols, int type);
GMat Mat_NewFromBytes(int rows, int cols, int type, struct ByteArray buf);
GMat Mat_FromPtr(GMat m, int rows, int cols, int type, int prows, int pcols);
void Mat_Close(GMat m);
int Mat_Empty(GMat m);
GMat Mat_Clone(GMat m);
void Mat_CopyTo(GMat m, GMat dst);
int Mat_Total(GMat m);
void Mat_Size(GMat m, IntVector* res);
void Mat_CopyToWithMask(GMat m, GMat dst, GMat mask);
void Mat_ConvertTo(GMat m, GMat dst, int type);
struct ByteArray Mat_ToBytes(GMat m);
struct ByteArray Mat_DataPtr(GMat m);
GMat Mat_Region(GMat m, Rect r);
GMat Mat_Reshape(GMat m, int cn, int rows);
void Mat_PatchNaNs(GMat m);
GMat Mat_ConvertFp16(GMat m);
Scalar Mat_Mean(GMat m);
Scalar Mat_MeanWithMask(GMat m, GMat mask);
GMat Mat_Sqrt(GMat m);
int Mat_Rows(GMat m);
int Mat_Cols(GMat m);
int Mat_Channels(GMat m);
int Mat_Type(GMat m);
int Mat_Step(GMat m);

uint8_t Mat_GetUChar(GMat m, int row, int col);
uint8_t Mat_GetUChar3(GMat m, int x, int y, int z);
int8_t Mat_GetSChar(GMat m, int row, int col);
int8_t Mat_GetSChar3(GMat m, int x, int y, int z);
int16_t Mat_GetShort(GMat m, int row, int col);
int16_t Mat_GetShort3(GMat m, int x, int y, int z);
int32_t Mat_GetInt(GMat m, int row, int col);
int32_t Mat_GetInt3(GMat m, int x, int y, int z);
float Mat_GetFloat(GMat m, int row, int col);
float Mat_GetFloat3(GMat m, int x, int y, int z);
double Mat_GetDouble(GMat m, int row, int col);
double Mat_GetDouble3(GMat m, int x, int y, int z);

void Mat_SetTo(GMat m, Scalar value);
void Mat_SetUChar(GMat m, int row, int col, uint8_t val);
void Mat_SetUChar3(GMat m, int x, int y, int z, uint8_t val);
void Mat_SetSChar(GMat m, int row, int col, int8_t val);
void Mat_SetSChar3(GMat m, int x, int y, int z, int8_t val);
void Mat_SetShort(GMat m, int row, int col, int16_t val);
void Mat_SetShort3(GMat m, int x, int y, int z, int16_t val);
void Mat_SetInt(GMat m, int row, int col, int32_t val);
void Mat_SetInt3(GMat m, int x, int y, int z, int32_t val);
void Mat_SetFloat(GMat m, int row, int col, float val);
void Mat_SetFloat3(GMat m, int x, int y, int z, float val);
void Mat_SetDouble(GMat m, int row, int col, double val);
void Mat_SetDouble3(GMat m, int x, int y, int z, double val);

void Mat_AddUChar(GMat m, uint8_t val);
void Mat_SubtractUChar(GMat m, uint8_t val);
void Mat_MultiplyUChar(GMat m, uint8_t val);
void Mat_DivideUChar(GMat m, uint8_t val);
void Mat_AddFloat(GMat m, float val);
void Mat_SubtractFloat(GMat m, float val);
void Mat_MultiplyFloat(GMat m, float val);
void Mat_DivideFloat(GMat m, float val);
GMat Mat_MultiplyMatrix(GMat x, GMat y);

GMat Mat_T(GMat x);

void LUT(GMat src, GMat lut, GMat dst);

void Mat_AbsDiff(GMat src1, GMat src2, GMat dst);
void Mat_Add(GMat src1, GMat src2, GMat dst);
void Mat_AddWeighted(GMat src1, double alpha, GMat src2, double beta, double gamma, GMat dst);
void Mat_BitwiseAnd(GMat src1, GMat src2, GMat dst);
void Mat_BitwiseAndWithMask(GMat src1, GMat src2, GMat dst, GMat mask);
void Mat_BitwiseNot(GMat src1, GMat dst);
void Mat_BitwiseNotWithMask(GMat src1, GMat dst, GMat mask);
void Mat_BitwiseOr(GMat src1, GMat src2, GMat dst);
void Mat_BitwiseOrWithMask(GMat src1, GMat src2, GMat dst, GMat mask);
void Mat_BitwiseXor(GMat src1, GMat src2, GMat dst);
void Mat_BitwiseXorWithMask(GMat src1, GMat src2, GMat dst, GMat mask);
void Mat_Compare(GMat src1, GMat src2, GMat dst, int ct);
void Mat_BatchDistance(GMat src1, GMat src2, GMat dist, int dtype, GMat nidx, int normType, int K,
                       GMat mask, int update, bool crosscheck);
int Mat_BorderInterpolate(int p, int len, int borderType);
void Mat_CalcCovarMatrix(GMat samples, GMat covar, GMat mean, int flags, int ctype);
void Mat_CartToPolar(GMat x, GMat y, GMat magnitude, GMat angle, bool angleInDegrees);
bool Mat_CheckRange(GMat m);
void Mat_CompleteSymm(GMat m, bool lowerToUpper);
void Mat_ConvertScaleAbs(GMat src, GMat dst, double alpha, double beta);
void Mat_CopyMakeBorder(GMat src, GMat dst, int top, int bottom, int left, int right, int borderType,
                        Scalar value);
int Mat_CountNonZero(GMat src);
void Mat_DCT(GMat src, GMat dst, int flags);
double Mat_Determinant(GMat m);
void Mat_DFT(GMat m, GMat dst, int flags);
void Mat_Divide(GMat src1, GMat src2, GMat dst);
bool Mat_Eigen(GMat src, GMat eigenvalues, GMat eigenvectors);
void Mat_EigenNonSymmetric(GMat src, GMat eigenvalues, GMat eigenvectors);
void Mat_Exp(GMat src, GMat dst);
void Mat_ExtractChannel(GMat src, GMat dst, int coi);
void Mat_FindNonZero(GMat src, GMat idx);
void Mat_Flip(GMat src, GMat dst, int flipCode);
void Mat_Gemm(GMat src1, GMat src2, double alpha, GMat src3, double beta, GMat dst, int flags);
int Mat_GetOptimalDFTSize(int vecsize);
void Mat_Hconcat(GMat src1, GMat src2, GMat dst);
void Mat_Vconcat(GMat src1, GMat src2, GMat dst);
void Rotate(GMat src, GMat dst, int rotationCode);
void Mat_Idct(GMat src, GMat dst, int flags);
void Mat_Idft(GMat src, GMat dst, int flags, int nonzeroRows);
void Mat_InRange(GMat src, GMat lowerb, GMat upperb, GMat dst);
void Mat_InRangeWithScalar(GMat src, const Scalar lowerb, const Scalar upperb, GMat dst);
void Mat_InsertChannel(GMat src, GMat dst, int coi);
double Mat_Invert(GMat src, GMat dst, int flags);
double KMeans(GMat data, int k, GMat bestLabels, GTermCriteria criteria, int attempts, int flags, GMat centers);
double KMeansPoints(Contour points, int k, GMat bestLabels, GTermCriteria criteria, int attempts, int flags, GMat centers);
void Mat_Log(GMat src, GMat dst);
void Mat_Magnitude(GMat x, GMat y, GMat magnitude);
void Mat_Max(GMat src1, GMat src2, GMat dst);
void Mat_MeanStdDev(GMat src, GMat dstMean, GMat dstStdDev);
void Mat_Merge(struct Mats mats, GMat dst);
void Mat_Min(GMat src1, GMat src2, GMat dst);
void Mat_MinMaxIdx(GMat m, double* minVal, double* maxVal, int* minIdx, int* maxIdx);
void Mat_MinMaxLoc(GMat m, double* minVal, double* maxVal, Point* minLoc, Point* maxLoc);
void Mat_MulSpectrums(GMat a, GMat b, GMat c, int flags);
void Mat_Multiply(GMat src1, GMat src2, GMat dst);
void Mat_Subtract(GMat src1, GMat src2, GMat dst);
void Mat_Normalize(GMat src, GMat dst, double alpha, double beta, int typ);
double Norm(GMat src1, int normType);
void Mat_PerspectiveTransform(GMat src, GMat dst, GMat tm);
bool Mat_Solve(GMat src1, GMat src2, GMat dst, int flags);
int Mat_SolveCubic(GMat coeffs, GMat roots);
double Mat_SolvePoly(GMat coeffs, GMat roots, int maxIters);
void Mat_Reduce(GMat src, GMat dst, int dim, int rType, int dType);
void Mat_Repeat(GMat src, int nY, int nX, GMat dst);
void Mat_ScaleAdd(GMat src1, double alpha, GMat src2, GMat dst);
void Mat_SetIdentity(GMat src, double scalar);
void Mat_Sort(GMat src, GMat dst, int flags);
void Mat_SortIdx(GMat src, GMat dst, int flags);
void Mat_Split(GMat src, struct Mats* mats);
void Mat_Subtract(GMat src1, GMat src2, GMat dst);
Scalar Mat_Trace(GMat src);
void Mat_Transform(GMat src, GMat dst, GMat tm);
void Mat_Transpose(GMat src, GMat dst);
void Mat_PolarToCart(GMat magnitude, GMat degree, GMat x, GMat y, bool angleInDegrees);
void Mat_Pow(GMat src, double power, GMat dst);
void Mat_Phase(GMat x, GMat y, GMat angle, bool angleInDegrees);
Scalar Mat_Sum(GMat src1);

GTermCriteria TermCriteria_New(int typ, int maxCount, double epsilon);

int64_t GetCVTickCount();
double GetTickFrequency();

GMat Mat_rowRange(GMat m,int startrow,int endrow);
GMat Mat_colRange(GMat m,int startrow,int endrow);

void IntVector_Close(struct IntVector ivec);

GPointVector PointVector_NewFromPoints(Contour points);
void PointVector_Close(GPointVector p);

void* Mat_Data(GMat m);

#ifdef __cplusplus
}
#endif

#endif //_OPENCV3_CORE_H_
