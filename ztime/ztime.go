// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package ztime

import (
	"sort"
	"time"

	"github.com/6tail/tyme4go/tyme"
	"github.com/cockroachdb/errors"
	"github.com/dromara/carbon/v2"
	"github.com/ergoapi/util/common"
	"github.com/ergoapi/util/exstr"
)

func init() {
	carbon.SetTimezone("Asia/Shanghai")
}

// YesterdayNow 昨天此刻
//
// Deprecated: 请使用 carbon.Yesterday("Asia/Shanghai").ToDateTimeString()。
func YesterdayNow() string {
	return carbon.Yesterday().ToDateTimeString()
}

// YesterdayDate 昨天日期
//
// Deprecated: 请使用 carbon.Yesterday("Asia/Shanghai").ToDateString()。
func YesterdayDate() string {
	return carbon.Yesterday().ToDateString()
}

// YesterdayTimestamp 昨天时间戳秒
//
// Deprecated: 请使用 carbon.Yesterday("Asia/Shanghai").Timestamp()。
func YesterdayTimestamp() int64 {
	return carbon.Yesterday().Timestamp()
}

// Now 当前时间
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").ToDateTimeString()。
func Now() string {
	return carbon.Now().ToDateTimeString()
}

// NowDate 今天日期
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").ToDateString()。
func NowDate() string {
	return carbon.Now().ToDateString()
}

// NowTimestamp 当前时间戳秒
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").Timestamp()。
func NowTimestamp() int64 {
	return carbon.Now().Timestamp()
}

// TomorrowNow 明天此刻
//
// Deprecated: 请使用 carbon.Tomorrow("Asia/Shanghai").ToDateTimeString()。
func TomorrowNow() string {
	return carbon.Tomorrow().ToDateTimeString()
}

// TomorrowDate 明天日期
//
// Deprecated: 请使用 carbon.Tomorrow("Asia/Shanghai").ToDateString()。
func TomorrowDate() string {
	return carbon.Tomorrow().ToDateString()
}

// TomorrowTimestamp 明天时间戳秒
//
// Deprecated: 请使用 carbon.Tomorrow("Asia/Shanghai").Timestamp()。
func TomorrowTimestamp() int64 {
	return carbon.Tomorrow().Timestamp()
}

// Minute 当前时间minutes分钟数后
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddMinutes(minutes).ToDateTimeString()。
func Minute(minutes int) string {
	return carbon.Now().AddMinutes(minutes).ToDateTimeString()
}

// MinuteTimestamp 当前时间minutes分钟数后时间戳秒
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddMinutes(minutes).Timestamp()。
func MinuteTimestamp(minutes int) int64 {
	return carbon.Now().AddMinutes(minutes).Timestamp()
}

// Hour 当前时间hours小时数后
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddHours(hours).ToDateTimeString()。
func Hour(hours int) string {
	return carbon.Now().AddHours(hours).ToDateTimeString()
}

// HourTimestamp 当前时间hours小时数后时间戳秒
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddHours(hours).Timestamp()。
func HourTimestamp(hours int) int64 {
	return carbon.Now().AddHours(hours).Timestamp()
}

// HourDate 当前时间hours小时数后日期
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddHours(hours).ToDateString()。
func HourDate(hours int) string {
	return carbon.Now().AddHours(hours).ToDateString()
}

// Day 当前时间day天数后
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddDays(day).ToDateTimeString()。
func Day(day int) string {
	return carbon.Now().AddDays(day).ToDateTimeString()
}

// DayDate 当前时间day天数后日期
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddDays(day).ToDateString()。
func DayDate(day int) string {
	return carbon.Now().AddDays(day).ToDateString()
}

// Month 当前时间month月数后
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddMonthsNoOverflow(month).ToDateTimeString()。
func Month(month int) string {
	return carbon.Now().AddMonthsNoOverflow(month).ToDateTimeString()
}

// MonthDate 当前时间month月数后日期
//
// Deprecated: 请使用 carbon.Now("Asia/Shanghai").AddMonthsNoOverflow(month).ToDateString()。
func MonthDate(month int) string {
	return carbon.Now().AddMonthsNoOverflow(month).ToDateString()
}

// DaysInYear 获取指定时间所在年份的天数, 如果未指定时间, 则获取当前时间所在年份的天数
func DaysInYear(t ...string) int {
	if len(t) == 0 {
		return carbon.Now().DaysInYear()
	}
	// t 格式为 2019-08-05 13:14:15
	return carbon.Parse(t[0]).DaysInYear()
}

// LunarDaysInYear 获取指定时间所在年份的农历天数, 如果未指定时间, 则获取当前时间所在年份的农历天数
func LunarDaysInYear(t ...string) int {
	var year int
	if len(t) == 0 {
		year = carbon.Now().Year()
	} else {
		year = carbon.Parse(t[0]).Year()
	}
	ly, err := tyme.LunarYear{}.FromYear(year)
	if err != nil {
		return 0
	}
	return ly.GetDayCount()
}

// DaysInMonth 获取指定时间所在月份的天数, 如果未指定时间, 则获取当前时间所在月份的天数
func DaysInMonth(t ...string) int {
	if len(t) == 0 {
		return carbon.Now().DaysInMonth()
	}
	// t 格式为 2019-08-05 13:14:15
	return carbon.Parse(t[0]).DaysInMonth()
}

// LunarDaysInMonth 获取指定时间所在月份的农历天数, 如果未指定时间, 则获取当前时间所在月份的农历天数
func LunarDaysInMonth(t ...string) int {
	var year, month int
	if len(t) == 0 {
		year = carbon.Now().Year()
		month = carbon.Now().Month()
	} else {
		year = carbon.Parse(t[0]).Year()
		month = carbon.Parse(t[0]).Month()
	}
	lm, err := tyme.LunarMonth{}.FromYm(year, month)
	if err != nil {
		return 0
	}
	return lm.GetDayCount()
}

// Age 获取年龄
func Age(t string) int {
	return carbon.Parse(t).Age()
}

// Season 获取当前季节
func Season() string {
	return carbon.Now().SetLocale("en").Season()
}

// Constellation 获取星座
func Constellation(t ...string) string {
	if len(t) == 0 {
		return carbon.Now().SetLocale("en").Constellation()
	}
	// t 格式为 2019-08-05 13:14:15
	return carbon.Parse(t[0]).SetLocale("en").Constellation()
}

// WeekOfYear 获取当前时间所在周数
func WeekOfYear() int {
	return carbon.Now().WeekOfYear()
}

// DayOfYear 获取当前时间所在年的第几天
func DayOfYear() int {
	return carbon.Now().DayOfYear()
}

// DayOfWeek 获取当前时间所在周的第几天
func DayOfWeek() int {
	return carbon.Now().DayOfWeek()
}

// YearStartEnd 获取年份开始和结束时间
func YearStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfYear().ToDateTimeString(), c.EndOfYear().ToDateTimeString()
}

// YearStartEndTimestamp 获取年份开始和结束时间戳
func YearStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfYear().Timestamp(), c.EndOfYear().Timestamp()
}

// YearStartEndDate 获取年份开始和结束日期
func YearStartEndDate(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfYear().ToDateString(), c.EndOfYear().ToDateString()
}

// QuarterStartEnd 获取当前时间所在季度的开始和结束时间
func QuarterStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfQuarter().ToDateTimeString(), c.EndOfQuarter().ToDateTimeString()
}

// QuarterStartEndTimestamp 获取当前时间所在季度的开始和结束时间戳
func QuarterStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfQuarter().Timestamp(), c.EndOfQuarter().Timestamp()
}

// QuarterStartEndDate 获取当前时间所在季度的开始和结束日期
func QuarterStartEndDate(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfQuarter().ToDateString(), c.EndOfQuarter().ToDateString()
}

// MonthStartEnd 获取月份开始和结束时间
func MonthStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfMonth().ToDateTimeString(), c.EndOfMonth().ToDateTimeString()
}

// MonthStartEndTimestamp 获取月份开始和结束时间戳
func MonthStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfMonth().Timestamp(), c.EndOfMonth().Timestamp()
}

// MonthStartEndDate 获取月份开始和结束日期
func MonthStartEndDate(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfMonth().ToDateString(), c.EndOfMonth().ToDateString()
}

// WeekStartEnd 获取周开始和结束时间
func WeekStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfWeek().ToDateTimeString(), c.EndOfWeek().ToDateTimeString()
}

// WeekStartEndTimestamp 获取周开始和结束时间戳
func WeekStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfWeek().Timestamp(), c.EndOfWeek().Timestamp()
}

// WeekStartEndDate 获取周开始和结束日期
func WeekStartEndDate(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfWeek().ToDateString(), c.EndOfWeek().ToDateString()
}

// DayStartEnd 获取日开始和结束时间
func DayStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfDay().ToDateTimeString(), c.EndOfDay().ToDateTimeString()
}

// DayStartEndTimestamp 获取日开始和结束时间戳
func DayStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfDay().Timestamp(), c.EndOfDay().Timestamp()
}

// DayStartEndDate 获取日开始和结束日期
func DayStartEndDate(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfDay().ToDateString(), c.EndOfDay().ToDateString()
}

// HourStartEnd 获取小时开始和结束时间
func HourStartEnd(t ...string) (string, string) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfHour().ToDateTimeString(), c.EndOfHour().ToDateTimeString()
}

// HourStartEndTimestamp 获取小时开始和结束时间戳
func HourStartEndTimestamp(t ...string) (int64, int64) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	return c.StartOfHour().Timestamp(), c.EndOfHour().Timestamp()
}

// ToLunar 转换为农历日期 2020-06-16
func ToLunar(t ...string) string {
	if len(t) == 0 {
		return carbon.Now().Lunar().String()
	}
	// t 格式为 2020-08-05
	return carbon.Parse(t[0]).Lunar().String()
}

// ToLunarDate 转换为农历日期 二零二零年六月十六
func ToLunarDate(t ...string) string {
	if len(t) == 0 {
		return carbon.Now().Lunar().ToDateString()
	}
	// t 格式为 2020-08-05
	return carbon.Parse(t[0]).Lunar().ToDateString()
}

// LunarAnimal 获取农历生肖
func LunarAnimal(t ...string) string {
	if len(t) == 0 {
		return carbon.Now().Lunar().Animal()
	}
	// t 格式为 2020-08-05
	return carbon.Parse(t[0]).Lunar().Animal()
}

// ParseTimestamp 解析时间戳为时间字符串
func ParseTimestamp(t int64) string {
	return carbon.CreateFromTimestamp(t).ToDateTimeString()
}

// ParseTimestampDate 解析时间戳为日期字符串
func ParseTimestampDate(t int64) string {
	return carbon.CreateFromTimestamp(t).ToDateString()
}

// ParseTimestampMilli 解析毫秒时间戳为时间字符串
func ParseTimestampMilli(t int64) string {
	return carbon.CreateFromTimestampMilli(t).ToDateTimeString()
}

// ParseTimestampMilliDate 解析毫秒时间戳为日期字符串
func ParseTimestampMilliDate(t int64) string {
	return carbon.CreateFromTimestampMilli(t).ToDateString()
}

// ParseString 解析时间字符串为时间字符串
func ParseString(t string) string {
	return carbon.Parse(t).ToDateTimeString()
}

// ParseStringDate 解析时间字符串为日期字符串
func ParseStringDate(t string) string {
	return carbon.Parse(t).ToDateString()
}

// NowShiChen 获取当前时辰
func NowShiChen() string {
	now := time.Now()
	sd, err := tyme.SolarDay{}.FromYmd(now.Year(), int(now.Month()), now.Day())
	if err != nil {
		return ""
	}
	ld := sd.GetLunarDay()
	lh, err := tyme.LunarHour{}.FromYmdHms(ld.GetYear(), ld.GetMonth(), ld.GetDay(), now.Hour(), now.Minute(), now.Second())
	if err != nil {
		return ""
	}
	return lh.GetSixtyCycle().GetName()
}

// DayFestivals 获取指定日期节假日信息, 包含传统节假日和法定节假日
func DayFestivals(t ...string) []string {
	var timeStr string
	if len(t) == 0 {
		timeStr = time.Now().Format(common.DefaultTimeLayout)
	} else {
		timeStr = t[0]
	}
	c := carbon.Parse(timeStr)
	sd, err := tyme.SolarDay{}.FromYmd(c.Year(), c.Month(), c.Day())
	if err != nil {
		return nil
	}
	fs := make([]string, 0)
	ld := sd.GetLunarDay()
	if f := ld.GetFestival(); f != nil {
		fs = append(fs, f.GetName())
	}
	if f := sd.GetFestival(); f != nil {
		fs = append(fs, f.GetName())
	}
	sort.Strings(fs)
	fs = exstr.DuplicateStrElement(fs)
	return fs
}

type YiGi struct {
	Date string   `json:"date"`
	Yi   []string `json:"yi"`
	Gi   []string `json:"gi"`
}

// DayYiGi 获取指定日期宜忌
func DayYiGi(t ...string) YiGi {
	var timeStr string
	if len(t) == 0 {
		timeStr = time.Now().Format(common.DefaultTimeLayout)
	} else {
		timeStr = t[0]
	}
	c := carbon.Parse(timeStr)
	yg := YiGi{
		Date: c.ToDateString(),
	}
	sd, err := tyme.SolarDay{}.FromYmd(c.Year(), c.Month(), c.Day())
	if err != nil {
		return yg
	}
	ld := sd.GetLunarDay()
	yg.Yi = make([]string, 0)
	if recommends, err := ld.GetRecommends(); err == nil {
		for _, r := range recommends {
			yg.Yi = append(yg.Yi, r.GetName())
		}
	}
	yg.Gi = make([]string, 0)
	if avoids, err := ld.GetAvoids(); err == nil {
		for _, a := range avoids {
			yg.Gi = append(yg.Gi, a.GetName())
		}
	}
	return yg
}

// DayInfo 日期综合信息
type DayInfo struct {
	Date            string        `json:"date"`              // 公历日期
	DayOfYear       int           `json:"day_of_year"`       // 第几天
	WeekOfYear      int           `json:"week_of_year"`      // 第几周
	IsWork          bool          `json:"is_work"`           // 今天是否是工作日
	IsAdjust        bool          `json:"is_adjust"`         // 是否是调休工作日
	YesterdayIsWork bool          `json:"yesterday_is_work"` // 昨天是否是工作日
	YesterdayAdjust bool          `json:"yesterday_adjust"`  // 昨天是否是调休工作日
	TomorrowIsWork  bool          `json:"tomorrow_is_work"`  // 明天是否是工作日
	TomorrowAdjust  bool          `json:"tomorrow_adjust"`   // 明天是否是调休工作日
	Festival        *FestivalInfo `json:"festival"`          // 今天的节日信息
	TomorrowFest    *FestivalInfo `json:"tomorrow_festival"` // 明天的节日信息
	LunarDate       string        `json:"lunar_date"`        // 农历日期
	LunarSeason     string        `json:"lunar_season"`      // 农历季节
	SolarTerm       string        `json:"solar_term"`        // 节气
	SolarTermDay    int           `json:"solar_term_day"`    // 节气第几天
	DogDay          *PeriodInfo   `json:"dog_day"`           // 三伏天
	NineDay         *PeriodInfo   `json:"nine_day"`          // 数九天
	PlumRainDay     *PeriodInfo   `json:"plum_rain_day"`     // 梅雨天
	Yi              []string      `json:"yi"`                // 宜
	Gi              []string      `json:"gi"`                // 忌
}

// FestivalInfo 节日信息
type FestivalInfo struct {
	Name          string `json:"name"`           // 节日名称
	Type          string `json:"type"`           // solar=公历现代节日, lunar=农历传统节日
	IsOff         bool   `json:"is_off"`         // 是否放假
	HolidayDay    int    `json:"holiday_day"`    // 假期第几天(不在假期中为0)
	HolidayLeft   int    `json:"holiday_left"`   // 假期还剩多少天(不在假期中为0)
	DataAvailable bool   `json:"data_available"` // 放假安排数据是否已发布
}

// PeriodInfo 特殊时段详情(三伏天/数九天/梅雨天)
type PeriodInfo struct {
	Name     string `json:"name"`      // 阶段名称
	Day      int    `json:"day"`       // 当前阶段第几天
	DaysLeft int    `json:"days_left"` // 距离结束还有多少天
}

// GetDayInfo 获取指定日期的综合信息，不传参数则使用当前日期
func GetDayInfo(t ...string) (*DayInfo, error) {
	var c *carbon.Carbon
	if len(t) == 0 {
		c = carbon.Now()
	} else {
		c = carbon.Parse(t[0])
	}
	if c.IsInvalid() {
		return nil, errors.New("invalid date format")
	}

	sd, err := tyme.SolarDay{}.FromYmd(c.Year(), c.Month(), c.Day())
	if err != nil {
		return nil, err
	}
	ld := sd.GetLunarDay()
	lm := ld.GetLunarMonth()

	info := &DayInfo{
		Date:        c.ToDateString(),
		DayOfYear:   c.DayOfYear(),
		WeekOfYear:  c.WeekOfYear(),
		LunarDate:   ld.String(),
		LunarSeason: lm.GetSeason().GetName(),
	}

	// 今天工作日判断
	info.IsWork, info.IsAdjust = dayWorkInfo(*sd)

	// 昨天工作日判断
	info.YesterdayIsWork, info.YesterdayAdjust = dayWorkInfo(sd.Next(-1))

	// 明天工作日判断
	info.TomorrowIsWork, info.TomorrowAdjust = dayWorkInfo(sd.Next(1))

	// 今天节日信息
	info.Festival = buildFestivalInfo(*sd, ld)

	// 明天节日信息
	tmr := sd.Next(1)
	tmrLd := tmr.GetLunarDay()
	info.TomorrowFest = buildFestivalInfo(tmr, tmrLd)

	// 节气
	termDay := sd.GetTermDay()
	info.SolarTerm = termDay.GetSolarTerm().GetName()
	info.SolarTermDay = termDay.GetDayIndex() + 1

	// 三伏天
	if dog := sd.GetDogDay(); dog != nil {
		daysLeft := 0
		for i := 1; i <= 60; i++ {
			if sd.Next(i).GetDogDay() == nil {
				daysLeft = i
				break
			}
		}
		info.DogDay = &PeriodInfo{
			Name:     dog.GetDog().GetName(),
			Day:      dog.GetDayIndex() + 1,
			DaysLeft: daysLeft,
		}
	}

	// 数九天
	if nine := sd.GetNineDay(); nine != nil {
		nineIdx := nine.GetNine().GetIndex()
		totalDay := nineIdx*9 + nine.GetDayIndex()
		info.NineDay = &PeriodInfo{
			Name:     nine.GetNine().GetName(),
			Day:      nine.GetDayIndex() + 1,
			DaysLeft: 81 - totalDay - 1,
		}
	}

	// 梅雨天
	if plum := sd.GetPlumRainDay(); plum != nil {
		daysLeft := 0
		if plum.GetPlumRain().GetIndex() == 0 {
			for i := 1; i <= 60; i++ {
				p := sd.Next(i).GetPlumRainDay()
				if p == nil || p.GetPlumRain().GetIndex() == 1 {
					daysLeft = i
					break
				}
			}
		}
		info.PlumRainDay = &PeriodInfo{
			Name:     plum.GetPlumRain().GetName(),
			Day:      plum.GetDayIndex() + 1,
			DaysLeft: daysLeft,
		}
	}

	// 宜忌
	info.Yi = make([]string, 0)
	if recommends, err := ld.GetRecommends(); err == nil {
		for _, r := range recommends {
			info.Yi = append(info.Yi, r.GetName())
		}
	}
	info.Gi = make([]string, 0)
	if avoids, err := ld.GetAvoids(); err == nil {
		for _, a := range avoids {
			info.Gi = append(info.Gi, a.GetName())
		}
	}

	return info, nil
}

// dayWorkInfo 判断指定公历日是否工作日及是否调休
func dayWorkInfo(sd tyme.SolarDay) (isWork bool, isAdjust bool) {
	if h := sd.GetLegalHoliday(); h != nil {
		return h.IsWork(), h.IsWork()
	}
	weekday := sd.GetWeek().GetIndex()
	if weekday == 0 || weekday == 6 {
		return false, false
	}
	return true, false
}

// hasHolidayData 判断指定年份是否有法定假日数据
func hasHolidayData(year int) bool {
	// tyme4go LegalHolidayData 数据起始于2001年，截止至当前已发布的年份
	// 通过尝试查询该年1月1日来判断是否有数据
	h, _ := tyme.LegalHoliday{}.FromYmd(year, 1, 1)
	return h != nil
}

// buildFestivalInfo 构建指定日期的节日信息
func buildFestivalInfo(sd tyme.SolarDay, ld tyme.LunarDay) *FestivalInfo {
	var info *FestivalInfo

	// 检查农历传统节日
	if f := ld.GetFestival(); f != nil {
		info = &FestivalInfo{
			Name:          f.GetName(),
			Type:          "lunar",
			DataAvailable: hasHolidayData(sd.GetYear()),
		}
	}

	// 检查公历现代节日
	if f := sd.GetFestival(); f != nil {
		info = &FestivalInfo{
			Name:          f.GetName(),
			Type:          "solar",
			DataAvailable: hasHolidayData(sd.GetYear()),
		}
	}

	// 如果没有节日，检查是否在法定假日中（如国庆假期第4天没有对应节日名，但仍在放假）
	h := sd.GetLegalHoliday()
	if h != nil && !h.IsWork() {
		if info == nil {
			info = &FestivalInfo{
				Name:          h.GetName(),
				Type:          "legal",
				DataAvailable: true,
			}
		}
		info.IsOff = true
		info.DataAvailable = true
		// 计算假期第几天
		info.HolidayDay = 1
		for i := 1; i <= 30; i++ {
			prev := sd.Next(-i)
			ph := prev.GetLegalHoliday()
			if ph == nil || ph.IsWork() || ph.GetName() != h.GetName() {
				break
			}
			info.HolidayDay++
		}
		// 计算假期还剩多少天
		info.HolidayLeft = 0
		for i := 1; i <= 30; i++ {
			next := sd.Next(i)
			nh := next.GetLegalHoliday()
			if nh == nil || nh.IsWork() || nh.GetName() != h.GetName() {
				break
			}
			info.HolidayLeft++
		}
	} else if info != nil {
		info.DataAvailable = hasHolidayData(sd.GetYear())
	}

	return info
}
