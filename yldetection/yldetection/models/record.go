package models

import "gorm.io/gorm"

// const Main_stream = "main_stream"
// const Sub_stream = "sub_stream"
// const Main_stream = "stream0_"
// const Sub_stream = "stream1_"
// const Push_stream = "push_stream"
// const Main_stream = "101"
const Sub_stream = "102" //默认
// const Push_stream = "103"

// const Main_biterate = (6144000)
// const Main_biterate = (6144000 * 4)
// const Main_biterate = (12 * 1024 * 1000 * 1)
// const Main_biterate = (5 * 1024 * 1000 * 1)
// const Main_biterate = (2 * 1024 * 1000 * 1)
// const Main_biterate = (2 * 1024 * 1000 * 1)
// const Main_biterate = (3 * 1024 * 1000 * 1)
const Main_biterate = (4 * 1024 * 1000 * 1)

// const Main_biterate = (1 * 1024 * 1000 * 1)

// const Main_biterate = (1536 * 1000 * 1)
// const Main_biterate_Big = (6 * 1024 * 1000 * 1)
// const Main_biterate_Big = (8 * 1024 * 1000 * 1)
const Main_biterate_Big = (6 * 1024 * 1000 * 1)

// const Sub_biterate = (1536000)
// const Sub_biterate = (1048576)

// const Sub_biterate = (819200)
const Sub_biterate = (6 * 1024 * 100)

// const Sub_biterate = (1024 * 400)
// const Sub_biterate = (1024 * 800)

type Record struct {
	// 表字段
	gorm.Model
	FileName  string //文件的名字
	FilePath  string //文件的位置
	StartTime int64  //开始时间
	TimeLen   int    //时间长度

	App    string //录像要推的app名字
	Stream string //录像要推的stream自动

	RealStream string //直播流的stream名字
}

func addDefaultRecord() {
	if !DB.Migrator().HasTable(&Record{}) {
		DB.Migrator().CreateTable(&Record{})
	}
	DB.AutoMigrate(&Record{})

}

//新建
func (r *Record) Create() (uint, error) {
	if err := DB.Create(r).Error; err != nil {
		return 0, err
	}
	return r.ID, nil
}

func FindFileName(name string, stream string) (*Record, error) {
	record := &Record{}

	ret := DB.Where("file_name like ? and real_stream = ?", name+"%", stream).First(record)
	// ret := DB.Where("file_name like ? and stream like ?", name+"%", "%"+stream+"%").First(record)
	// ret := DB.Where("file_name like ? and stream = ?", name+"%", stream).First(record)

	return record, ret.Error
}

//数据删除
func RecordsRemove(stream string, end_time string, limit int) error {
	var (
		records []Record
		ids     []uint
		err     error
	)
	// err = DB.Limit(limit).Select([]string{"id"}).Where("created_at <= ? and stream like ?", end_time, "%"+stream+"%").Find(&records).Error
	err = DB.Limit(limit).Select([]string{"id"}).Where("created_at <= ? and real_stream = ?", end_time, stream).Find(&records).Error

	for _, record := range records {
		ids = append(ids, record.ID)
	}

	if len(ids) > 0 {
		// err = DB.Where("id in (?)", ids).Unscoped().Delete(&Record{}).Error
		err = DB.Where("id in (?)", ids).Delete(&Record{}).Error
	}

	return err
}

//获取数据
func ListRecords(stream string, start_time, end_time string) ([]Record, int64) {
	var (
		records []Record
		total   int64
	)
	dbChain := DB
	// if start_time != "" && end_time != "" {
	// 	dbChain = dbChain.Where("created_at >= ? and created_at <= ? and stream like ?", start_time, end_time, "%"+stream+"%")
	// } else if start_time != "" {
	// 	dbChain = dbChain.Where("created_at >= ? and stream like ?", start_time, "%"+stream+"%")
	// } else if end_time != "" {
	// 	dbChain = dbChain.Where("created_at <= ? and stream like ?", end_time, "%"+stream+"%")
	// }

	if start_time != "" && end_time != "" {
		dbChain = dbChain.Where("created_at >= ? and created_at <= ? and real_stream = ?", start_time, end_time, stream)
	} else if start_time != "" {
		dbChain = dbChain.Where("created_at >= ? and real_stream = ?", start_time, stream)
	} else if end_time != "" {
		dbChain = dbChain.Where("created_at <= ? and real_stream = ?", end_time, stream)
	}

	// 查询记录
	dbChain.Find(&records)
	// 计算总数用于分页
	dbChain.Count(&total)
	return records, total
}

//获取数据
func ListStartlenRecords(stream string, start_time, end_time int64) ([]Record, int64) {
	var (
		records []Record
		total   int64
	)
	dbChain := DB
	// if start_time != 0 && end_time != 0 {
	// 	dbChain = dbChain.Where("start_time >= ? and start_time <= ? and stream like ?", start_time, end_time, "%"+stream+"%")
	// } else if start_time != 0 {
	// 	dbChain = dbChain.Where("start_time >= ? and stream like ?", start_time, "%"+stream+"%")
	// } else if end_time != 0 {
	// 	dbChain = dbChain.Where("start_time <= ? and stream like ?", end_time, "%"+stream+"%")
	// }
	if start_time != 0 && end_time != 0 {
		dbChain = dbChain.Where("start_time >= ? and start_time <= ? and real_stream = ?", start_time, end_time, stream)
	} else if start_time != 0 {
		dbChain = dbChain.Where("start_time >= ? and real_stream = ?", start_time, stream)
	} else if end_time != 0 {
		dbChain = dbChain.Where("start_time <= ? and real_stream = ?", end_time, stream)
	}

	// 查询记录
	dbChain.Find(&records)
	// 计算总数用于分页
	dbChain.Count(&total)
	return records, total
}
