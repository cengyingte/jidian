#include "core.h"
#include <string.h>

// Mat_New creates a new empty Mat
GMat Mat_New() {
    return new cv::Mat();
}

// Mat_NewWithSize creates a new GMat with a specific size dimension and number of channels.
GMat Mat_NewWithSize(int rows, int cols, int type) {
    return new cv::Mat(rows, cols, type, 0.0);
}

// Mat_NewFromScalar creates a new GMat from a Scalar. Intended to be used
// for GMat comparison operation such as InRange.
GMat Mat_NewFromScalar(Scalar ar, int type) {
    cv::Scalar c = cv::Scalar(ar.val1, ar.val2, ar.val3, ar.val4);
    return new cv::Mat(1, 1, type, c);
}

// Mat_NewWithSizeFromScalar creates a new GMat from a Scalar with a specific size dimension and number of channels
GMat Mat_NewWithSizeFromScalar(Scalar ar, int rows, int cols, int type) {
    cv::Scalar c = cv::Scalar(ar.val1, ar.val2, ar.val3, ar.val4);
    return new cv::Mat(rows, cols, type, c);
}

GMat Mat_NewFromBytes(int rows, int cols, int type, struct ByteArray buf) {
    return new cv::Mat(rows, cols, type, buf.data);
}

GMat Mat_FromPtr(GMat m, int rows, int cols, int type, int prow, int pcol) {
    return new cv::Mat(rows, cols, type, m->ptr(prow, pcol));
}

// Mat_Close deletes an existing Mat
void Mat_Close(GMat m) {
    delete m;
}

// Mat_Empty tests if a GMat is empty
int Mat_Empty(GMat m) {
    return m->empty();
}

// Mat_Clone returns a clone of this Mat
GMat Mat_Clone(GMat m) {
    return new cv::Mat(m->clone());
}

// Mat_CopyTo copies this GMat to another Mat.
void Mat_CopyTo(GMat m, GMat dst) {
    m->copyTo(*dst);
}

// Mat_CopyToWithMask copies this GMat to another GMat while applying the mask
void Mat_CopyToWithMask(GMat m, GMat dst, GMat mask) {
    m->copyTo(*dst, *mask);
}

void Mat_ConvertTo(GMat m, GMat dst, int type) {
    m->convertTo(*dst, type);
}

// Mat_ToBytes returns the bytes representation of the underlying data.
struct ByteArray Mat_ToBytes(GMat m) {
    return toByteArray(reinterpret_cast<const char*>(m->data), m->total() * m->elemSize());
}

struct ByteArray Mat_DataPtr(GMat m) {
    return ByteArray {reinterpret_cast<char*>(m->data), static_cast<int>(m->total() * m->elemSize())};
}

// Mat_Region returns a GMat of a region of another Mat
GMat Mat_Region(GMat m, Rect r) {
    return new cv::Mat(*m, cv::Rect(r.x, r.y, r.width, r.height));
}

GMat Mat_Reshape(GMat m, int cn, int rows) {
    return new cv::Mat(m->reshape(cn, rows));
}

void Mat_PatchNaNs(GMat m) {
    cv::patchNaNs(*m);
}

GMat Mat_ConvertFp16(GMat m) {
    GMat dst = new cv::Mat();
    cv::convertFp16(*m, *dst);
    return dst;
}

GMat Mat_Sqrt(GMat m) {
    GMat dst = new cv::Mat();
    cv::sqrt(*m, *dst);
    return dst;
}

// Mat_Mean calculates the mean value M of array elements, independently for each channel, and return it as Scalar vector
Scalar Mat_Mean(GMat m) {
    cv::Scalar c = cv::mean(*m);
    Scalar scal = Scalar();
    scal.val1 = c.val[0];
    scal.val2 = c.val[1];
    scal.val3 = c.val[2];
    scal.val4 = c.val[3];
    return scal;
}

// Mat_MeanWithMask calculates the mean value M of array elements,
// independently for each channel, and returns it as Scalar vector
// while applying the mask.

Scalar Mat_MeanWithMask(GMat m, GMat mask){
    cv::Scalar c = cv::mean(*m, *mask);
    Scalar scal = Scalar();
    scal.val1 = c.val[0];
    scal.val2 = c.val[1];
    scal.val3 = c.val[2];
    scal.val4 = c.val[3];
    return scal;
}

void LUT(GMat src, GMat lut, GMat dst) {
    cv::LUT(*src, *lut, *dst);
}

void* Mat_Data(GMat m) {
    return m->data;
}

// Mat_Rows returns how many rows in this Mat.
int Mat_Rows(GMat m) {
    return m->rows;
}

// Mat_Cols returns how many columns in this Mat.
int Mat_Cols(GMat m) {
    return m->cols;
}

// Mat_Channels returns how many channels in this Mat.
int Mat_Channels(GMat m) {
    return m->channels();
}

// Mat_Type returns the type from this Mat.
int Mat_Type(GMat m) {
    return m->type();
}

// Mat_Step returns the number of bytes each matrix row occupies.
int Mat_Step(GMat m) {
    return m->step;
}

int Mat_Total(GMat m) {
    return m->total();
}

void Mat_Size(GMat m, IntVector* res) {
    cv::MatSize ms(m->size);
    int* ids = new int[ms.dims()];

    for (size_t i = 0; i < ms.dims(); ++i) {
        ids[i] = ms[i];
    }

    res->length = ms.dims();
    res->val = ids;
    return;
}

// Mat_GetUChar returns a specific row/col value from this GMat expecting
// each element to contain a schar aka CV_8U.
uint8_t Mat_GetUChar(GMat m, int row, int col) {
    return m->at<uchar>(row, col);
}

uint8_t Mat_GetUChar3(GMat m, int x, int y, int z) {
    return m->at<uchar>(x, y, z);
}

// Mat_GetSChar returns a specific row/col value from this GMat expecting
// each element to contain a schar aka CV_8S.
int8_t Mat_GetSChar(GMat m, int row, int col) {
    return m->at<schar>(row, col);
}

int8_t Mat_GetSChar3(GMat m, int x, int y, int z) {
    return m->at<schar>(x, y, z);
}

// Mat_GetShort returns a specific row/col value from this GMat expecting
// each element to contain a short aka CV_16S.
int16_t Mat_GetShort(GMat m, int row, int col) {
    return m->at<short>(row, col);
}

int16_t Mat_GetShort3(GMat m, int x, int y, int z) {
    return m->at<short>(x, y, z);
}

// Mat_GetInt returns a specific row/col value from this GMat expecting
// each element to contain an int aka CV_32S.
int32_t Mat_GetInt(GMat m, int row, int col) {
    return m->at<int>(row, col);
}

int32_t Mat_GetInt3(GMat m, int x, int y, int z) {
    return m->at<int>(x, y, z);
}

// Mat_GetFloat returns a specific row/col value from this GMat expecting
// each element to contain a float aka CV_32F.
float Mat_GetFloat(GMat m, int row, int col) {
    return m->at<float>(row, col);
}

float Mat_GetFloat3(GMat m, int x, int y, int z) {
    return m->at<float>(x, y, z);
}

// Mat_GetDouble returns a specific row/col value from this GMat expecting
// each element to contain a double aka CV_64F.
double Mat_GetDouble(GMat m, int row, int col) {
    return m->at<double>(row, col);
}

double Mat_GetDouble3(GMat m, int x, int y, int z) {
    return m->at<double>(x, y, z);
}

void Mat_SetTo(GMat m, Scalar value) {
    cv::Scalar c_value(value.val1, value.val2, value.val3, value.val4);
    m->setTo(c_value);
}

// Mat_SetUChar set a specific row/col value from this GMat expecting
// each element to contain a schar aka CV_8U.
void Mat_SetUChar(GMat m, int row, int col, uint8_t val) {
    m->at<uchar>(row, col) = val;
}

void Mat_SetUChar3(GMat m, int x, int y, int z, uint8_t val) {
    m->at<uchar>(x, y, z) = val;
}

// Mat_SetSChar set a specific row/col value from this GMat expecting
// each element to contain a schar aka CV_8S.
void Mat_SetSChar(GMat m, int row, int col, int8_t val) {
    m->at<schar>(row, col) = val;
}

void Mat_SetSChar3(GMat m, int x, int y, int z, int8_t val) {
    m->at<schar>(x, y, z) = val;
}

// Mat_SetShort set a specific row/col value from this GMat expecting
// each element to contain a short aka CV_16S.
void Mat_SetShort(GMat m, int row, int col, int16_t val) {
    m->at<short>(row, col) = val;
}

void Mat_SetShort3(GMat m, int x, int y, int z, int16_t val) {
    m->at<short>(x, y, z) = val;
}

// Mat_SetInt set a specific row/col value from this GMat expecting
// each element to contain an int aka CV_32S.
void Mat_SetInt(GMat m, int row, int col, int32_t val) {
    m->at<int>(row, col) = val;
}

void Mat_SetInt3(GMat m, int x, int y, int z, int32_t val) {
    m->at<int>(x, y, z) = val;
}

// Mat_SetFloat set a specific row/col value from this GMat expecting
// each element to contain a float aka CV_32F.
void Mat_SetFloat(GMat m, int row, int col, float val) {
    m->at<float>(row, col) = val;
}

void Mat_SetFloat3(GMat m, int x, int y, int z, float val) {
    m->at<float>(x, y, z) = val;
}

// Mat_SetDouble set a specific row/col value from this GMat expecting
// each element to contain a double aka CV_64F.
void Mat_SetDouble(GMat m, int row, int col, double val) {
    m->at<double>(row, col) = val;
}

void Mat_SetDouble3(GMat m, int x, int y, int z, double val) {
    m->at<double>(x, y, z) = val;
}

void Mat_AddUChar(GMat m, uint8_t val) {
    *m += val;
}

void Mat_SubtractUChar(GMat m, uint8_t val) {
    *m -= val;
}

void Mat_MultiplyUChar(GMat m, uint8_t val) {
    *m *= val;
}

void Mat_DivideUChar(GMat m, uint8_t val) {
    *m /= val;
}

void Mat_AddFloat(GMat m, float val) {
    *m += val;
}

void Mat_SubtractFloat(GMat m, float val) {
    *m -= val;
}

void Mat_MultiplyFloat(GMat m, float val) {
    *m *= val;
}

void Mat_DivideFloat(GMat m, float val) {
    *m /= val;
}

GMat Mat_MultiplyMatrix(GMat x, GMat y) {
    return new cv::Mat((*x) * (*y));
}

GMat Mat_T(GMat x) {
    return new cv::Mat(x->t());
}

void Mat_AbsDiff(GMat src1, GMat src2, GMat dst) {
    cv::absdiff(*src1, *src2, *dst);
}

void Mat_Add(GMat src1, GMat src2, GMat dst) {
    cv::add(*src1, *src2, *dst);
}

void Mat_AddWeighted(GMat src1, double alpha, GMat src2, double beta, double gamma, GMat dst) {
    cv::addWeighted(*src1, alpha, *src2, beta, gamma, *dst);
}

void Mat_BitwiseAnd(GMat src1, GMat src2, GMat dst) {
    cv::bitwise_and(*src1, *src2, *dst);
}

void Mat_BitwiseAndWithMask(GMat src1, GMat src2, GMat dst, GMat mask){
    cv::bitwise_and(*src1, *src2, *dst, *mask);
}

void Mat_BitwiseNot(GMat src1, GMat dst) {
    cv::bitwise_not(*src1, *dst);
}

void Mat_BitwiseNotWithMask(GMat src1, GMat dst, GMat mask) {
    cv::bitwise_not(*src1, *dst, *mask);
}

void Mat_BitwiseOr(GMat src1, GMat src2, GMat dst) {
    cv::bitwise_or(*src1, *src2, *dst);
}

void Mat_BitwiseOrWithMask(GMat src1, GMat src2, GMat dst, GMat mask) {
    cv::bitwise_or(*src1, *src2, *dst, *mask);
}

void Mat_BitwiseXor(GMat src1, GMat src2, GMat dst) {
    cv::bitwise_xor(*src1, *src2, *dst);
}

void Mat_BitwiseXorWithMask(GMat src1, GMat src2, GMat dst, GMat mask) {
    cv::bitwise_xor(*src1, *src2, *dst, *mask);
}

void Mat_BatchDistance(GMat src1, GMat src2, GMat dist, int dtype, GMat nidx, int normType, int K,
                       GMat mask, int update, bool crosscheck) {
    cv::batchDistance(*src1, *src2, *dist, dtype, *nidx, normType, K, *mask, update, crosscheck);
}

int Mat_BorderInterpolate(int p, int len, int borderType) {
    return cv::borderInterpolate(p, len, borderType);
}

void  Mat_CalcCovarMatrix(GMat samples, GMat covar, GMat mean, int flags, int ctype) {
    cv::calcCovarMatrix(*samples, *covar, *mean, flags, ctype);
}

void  Mat_CartToPolar(GMat x, GMat y, GMat magnitude, GMat angle, bool angleInDegrees) {
    cv::cartToPolar(*x, *y, *magnitude, *angle, angleInDegrees);
}

bool Mat_CheckRange(GMat m) {
    return cv::checkRange(*m);
}

void Mat_Compare(GMat src1, GMat src2, GMat dst, int ct) {
    cv::compare(*src1, *src2, *dst, ct);
}

int Mat_CountNonZero(GMat src) {
    return cv::countNonZero(*src);
}


void Mat_CompleteSymm(GMat m, bool lowerToUpper) {
    cv::completeSymm(*m, lowerToUpper);
}

void Mat_ConvertScaleAbs(GMat src, GMat dst, double alpha, double beta) {
    cv::convertScaleAbs(*src, *dst, alpha, beta);
}

void Mat_CopyMakeBorder(GMat src, GMat dst, int top, int bottom, int left, int right, int borderType,
                        Scalar value) {
    cv::Scalar c_value(value.val1, value.val2, value.val3, value.val4);
    cv::copyMakeBorder(*src, *dst, top, bottom, left, right, borderType, c_value);
}

void Mat_DCT(GMat src, GMat dst, int flags) {
    cv::dct(*src, *dst, flags);
}

double Mat_Determinant(GMat m) {
    return cv::determinant(*m);
}

void Mat_DFT(GMat m, GMat dst, int flags) {
    cv::dft(*m, *dst, flags);
}

void Mat_Divide(GMat src1, GMat src2, GMat dst) {
    cv::divide(*src1, *src2, *dst);
}

bool Mat_Eigen(GMat src, GMat eigenvalues, GMat eigenvectors) {
    return cv::eigen(*src, *eigenvalues, *eigenvectors);
}

void Mat_EigenNonSymmetric(GMat src, GMat eigenvalues, GMat eigenvectors) {
    cv::eigenNonSymmetric(*src, *eigenvalues, *eigenvectors);
}

void Mat_Exp(GMat src, GMat dst) {
    cv::exp(*src, *dst);
}

void Mat_ExtractChannel(GMat src, GMat dst, int coi) {
    cv::extractChannel(*src, *dst, coi);
}

void Mat_FindNonZero(GMat src, GMat idx) {
    cv::findNonZero(*src, *idx);
}

void Mat_Flip(GMat src, GMat dst, int flipCode) {
    cv::flip(*src, *dst, flipCode);
}

void Mat_Gemm(GMat src1, GMat src2, double alpha, GMat src3, double beta, GMat dst, int flags) {
    cv::gemm(*src1, *src2, alpha, *src3, beta, *dst, flags);
}

int Mat_GetOptimalDFTSize(int vecsize) {
    return cv::getOptimalDFTSize(vecsize);
}

void Mat_Hconcat(GMat src1, GMat src2, GMat dst) {
    cv::hconcat(*src1, *src2, *dst);
}

void Mat_Vconcat(GMat src1, GMat src2, GMat dst) {
    cv::vconcat(*src1, *src2, *dst);
}

void Rotate(GMat src, GMat dst, int rotateCode) {
    cv::rotate(*src, *dst, rotateCode);
}

void Mat_Idct(GMat src, GMat dst, int flags) {
    cv::idct(*src, *dst, flags);
}

void Mat_Idft(GMat src, GMat dst, int flags, int nonzeroRows) {
    cv::idft(*src, *dst, flags, nonzeroRows);
}

void Mat_InRange(GMat src, GMat lowerb, GMat upperb, GMat dst) {
    cv::inRange(*src, *lowerb, *upperb, *dst);
}

void Mat_InRangeWithScalar(GMat src, Scalar lowerb, Scalar upperb, GMat dst) {
    cv::Scalar lb = cv::Scalar(lowerb.val1, lowerb.val2, lowerb.val3, lowerb.val4);
    cv::Scalar ub = cv::Scalar(upperb.val1, upperb.val2, upperb.val3, upperb.val4);
    cv::inRange(*src, lb, ub, *dst);
}

void Mat_InsertChannel(GMat src, GMat dst, int coi) {
    cv::insertChannel(*src, *dst, coi);
}

double Mat_Invert(GMat src, GMat dst, int flags) {
    double ret = cv::invert(*src, *dst, flags);
    return ret;
}

double KMeans(GMat data, int k, GMat bestLabels, GTermCriteria  criteria, int attempts, int flags, GMat centers) {
    double ret = cv::kmeans(*data, k, *bestLabels, *criteria, attempts, flags, *centers);
    return ret;
}

double KMeansPoints(Contour points, int k, GMat bestLabels, GTermCriteria  criteria, int attempts, int flags, GMat centers) {
    std::vector<cv::Point2f> pts;

    for (size_t i = 0; i < points.length; i++) {
        pts.push_back(cv::Point2f(points.points[i].x, points.points[i].y));
    }
    double ret = cv::kmeans(pts, k, *bestLabels, *criteria, attempts, flags, *centers);
    return ret;
}

void Mat_Log(GMat src, GMat dst) {
    cv::log(*src, *dst);
}

void Mat_Magnitude(GMat x, GMat y, GMat magnitude) {
    cv::magnitude(*x, *y, *magnitude);
}

void Mat_Max(GMat src1, GMat src2, GMat dst) {
    cv::max(*src1, *src2, *dst);
}

void Mat_MeanStdDev(GMat src, GMat dstMean, GMat dstStdDev) {
    cv::meanStdDev(*src, *dstMean, *dstStdDev);
}

void Mat_Merge(struct Mats mats, GMat dst) {
    std::vector<cv::Mat> images;

    for (int i = 0; i < mats.length; ++i) {
        images.push_back(*mats.mats[i]);
    }

    cv::merge(images, *dst);
}

void Mat_Min(GMat src1, GMat src2, GMat dst) {
    cv::min(*src1, *src2, *dst);
}

void Mat_MinMaxIdx(GMat m, double* minVal, double* maxVal, int* minIdx, int* maxIdx) {
    cv::minMaxIdx(*m, minVal, maxVal, minIdx, maxIdx);
}

void Mat_MinMaxLoc(GMat m, double* minVal, double* maxVal, Point* minLoc, Point* maxLoc) {
    cv::Point cMinLoc;
    cv::Point cMaxLoc;
    cv::minMaxLoc(*m, minVal, maxVal, &cMinLoc, &cMaxLoc);

    minLoc->x = cMinLoc.x;
    minLoc->y = cMinLoc.y;
    maxLoc->x = cMaxLoc.x;
    maxLoc->y = cMaxLoc.y;
}

void Mat_MulSpectrums(GMat a, GMat b, GMat c, int flags) {
    cv::mulSpectrums(*a, *b, *c, flags);
}

void Mat_Multiply(GMat src1, GMat src2, GMat dst) {
    cv::multiply(*src1, *src2, *dst);
}

void Mat_Normalize(GMat src, GMat dst, double alpha, double beta, int typ) {
    cv::normalize(*src, *dst, alpha, beta, typ);
}

double Norm(GMat src1, int normType) {
    return cv::norm(*src1, normType);
}

void Mat_PerspectiveTransform(GMat src, GMat dst, GMat tm) {
    cv::perspectiveTransform(*src, *dst, *tm);
}

bool Mat_Solve(GMat src1, GMat src2, GMat dst, int flags) {
    return cv::solve(*src1, *src2, *dst, flags);
}

int Mat_SolveCubic(GMat coeffs, GMat roots) {
    return cv::solveCubic(*coeffs, *roots);
}

double Mat_SolvePoly(GMat coeffs, GMat roots, int maxIters) {
    return cv::solvePoly(*coeffs, *roots, maxIters);
}

void Mat_Reduce(GMat src, GMat dst, int dim, int rType, int dType) {
    cv::reduce(*src, *dst, dim, rType, dType);
}

void Mat_Repeat(GMat src, int nY, int nX, GMat dst) {
    cv::repeat(*src, nY, nX, *dst);
}

void Mat_ScaleAdd(GMat src1, double alpha, GMat src2, GMat dst) {
    cv::scaleAdd(*src1, alpha, *src2, *dst);
}

void Mat_SetIdentity(GMat src, double scalar) {
    cv::setIdentity(*src, scalar);
}

void Mat_Sort(GMat src, GMat dst, int flags) {
    cv::sort(*src, *dst, flags);
}

void Mat_SortIdx(GMat src, GMat dst, int flags) {
    cv::sortIdx(*src, *dst, flags);
}

void Mat_Split(GMat src, struct Mats* mats) {
    std::vector<cv::Mat> channels;
    cv::split(*src, channels);
    mats->mats = new GMat[channels.size()];

    for (size_t i = 0; i < channels.size(); ++i) {
        mats->mats[i] = new cv::Mat(channels[i]);
    }

    mats->length = (int)channels.size();
}

void Mat_Subtract(GMat src1, GMat src2, GMat dst) {
    cv::subtract(*src1, *src2, *dst);
}

Scalar Mat_Trace(GMat src) {
    cv::Scalar c = cv::trace(*src);
    Scalar scal = Scalar();
    scal.val1 = c.val[0];
    scal.val2 = c.val[1];
    scal.val3 = c.val[2];
    scal.val4 = c.val[3];
    return scal;
}

void Mat_Transform(GMat src, GMat dst, GMat tm) {
    cv::transform(*src, *dst, *tm);
}

void Mat_Transpose(GMat src, GMat dst) {
    cv::transpose(*src, *dst);
}

void Mat_PolarToCart(GMat magnitude, GMat degree, GMat x, GMat y, bool angleInDegrees) {
    cv::polarToCart(*magnitude, *degree, *x, *y, angleInDegrees);
}

void Mat_Pow(GMat src, double power, GMat dst) {
    cv::pow(*src, power, *dst);
}

void Mat_Phase(GMat x, GMat y, GMat angle, bool angleInDegrees) {
	cv::phase(*x, *y, *angle, angleInDegrees);
}


Scalar Mat_Sum(GMat src) {
    cv::Scalar c = cv::sum(*src);
    Scalar scal = Scalar();
    scal.val1 = c.val[0];
    scal.val2 = c.val[1];
    scal.val3 = c.val[2];
    scal.val4 = c.val[3];
    return scal;
}

// TermCriteria_New creates a new TermCriteria
GTermCriteria  TermCriteria_New(int typ, int maxCount, double epsilon) {
    return new cv::TermCriteria(typ, maxCount, epsilon);
}

void Contours_Close(struct Contours cs) {
    for (int i = 0; i < cs.length; i++) {
        Points_Close(cs.contours[i]);
    }

    delete[] cs.contours;
}

void KeyPoints_Close(struct KeyPoints ks) {
    delete[] ks.keypoints;
}

void Points_Close(Points ps) {
    for (size_t i = 0; i < ps.length; i++) {
        Point_Close(ps.points[i]);
    }

    delete[] ps.points;
}

void Point_Close(Point p) {}

void Rects_Close(struct Rects rs) {
    delete[] rs.rects;
}

void DMatches_Close(struct DMatches ds) {
    delete[] ds.dmatches;
}

void MultiDMatches_Close(struct MultiDMatches mds) {
    for (size_t i = 0; i < mds.length; i++) {
        DMatches_Close(mds.dmatches[i]);
    }

    delete[] mds.dmatches;
}

struct DMatches MultiDMatches_get(struct MultiDMatches mds, int index) {
    return mds.dmatches[index];
}

// since it is next to impossible to iterate over mats.mats on the cgo side
GMat Mats_get(struct Mats mats, int i) {
    return mats.mats[i];
}

void Mats_Close(struct Mats mats) {
    delete[] mats.mats;
}

void ByteArray_Release(struct ByteArray buf) {
    delete[] buf.data;
}

struct ByteArray toByteArray(const char* buf, int len) {
    ByteArray ret = {new char[len], len};
    memcpy(ret.data, buf, len);
    return ret;
}

int64 GetCVTickCount() {
    return cv::getTickCount();
}

double GetTickFrequency() {
    return cv::getTickFrequency();
}

GMat Mat_rowRange(GMat m,int startrow,int endrow) {
    return new cv::Mat(m->rowRange(startrow,endrow));
}

GMat Mat_colRange(GMat m,int startrow,int endrow) {
    return new cv::Mat(m->colRange(startrow,endrow));
}

void IntVector_Close(struct IntVector ivec) {
    delete[] ivec.val;
}

GPointVector PointVector_NewFromPoints(Contour points) {
    std::vector<cv::Point>* cntr = new std::vector<cv::Point>;

    for (size_t i = 0; i < points.length; i++) {
        cntr->push_back(cv::Point(points.points[i].x, points.points[i].y));
    }

    return cntr;
}

void PointVector_Close(GPointVector p) {
    p->clear();
    delete p;
}