// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package time

import (
	q "time"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("time", map[string]reg.DirectCallAdapter{
		"(*Duration).Abs":          method_ptr_Duration_Abs,
		"(*Duration).Hours":        method_ptr_Duration_Hours,
		"(*Duration).Microseconds": method_ptr_Duration_Microseconds,
		"(*Duration).Milliseconds": method_ptr_Duration_Milliseconds,
		"(*Duration).Minutes":      method_ptr_Duration_Minutes,
		"(*Duration).Nanoseconds":  method_ptr_Duration_Nanoseconds,
		"(*Duration).Round":        method_ptr_Duration_Round,
		"(*Duration).Seconds":      method_ptr_Duration_Seconds,
		"(*Duration).String":       method_ptr_Duration_String,
		"(*Duration).Truncate":     method_ptr_Duration_Truncate,
		"(*Location).String":       method_ptr_Location_String,
		"(*Month).String":          method_ptr_Month_String,
		"(*ParseError).Error":      method_ptr_ParseError_Error,
		"(*Ticker).Reset":          method_ptr_Ticker_Reset,
		"(*Ticker).Stop":           method_ptr_Ticker_Stop,
		"(*Time).Add":              method_ptr_Time_Add,
		"(*Time).AddDate":          method_ptr_Time_AddDate,
		"(*Time).After":            method_ptr_Time_After,
		"(*Time).AppendFormat":     method_ptr_Time_AppendFormat,
		"(*Time).Before":           method_ptr_Time_Before,
		"(*Time).Compare":          method_ptr_Time_Compare,
		"(*Time).Day":              method_ptr_Time_Day,
		"(*Time).Equal":            method_ptr_Time_Equal,
		"(*Time).Format":           method_ptr_Time_Format,
		"(*Time).GoString":         method_ptr_Time_GoString,
		"(*Time).GobDecode":        method_ptr_Time_GobDecode,
		"(*Time).Hour":             method_ptr_Time_Hour,
		"(*Time).In":               method_ptr_Time_In,
		"(*Time).IsDST":            method_ptr_Time_IsDST,
		"(*Time).IsZero":           method_ptr_Time_IsZero,
		"(*Time).Local":            method_ptr_Time_Local,
		"(*Time).Location":         method_ptr_Time_Location,
		"(*Time).Minute":           method_ptr_Time_Minute,
		"(*Time).Month":            method_ptr_Time_Month,
		"(*Time).Nanosecond":       method_ptr_Time_Nanosecond,
		"(*Time).Round":            method_ptr_Time_Round,
		"(*Time).Second":           method_ptr_Time_Second,
		"(*Time).String":           method_ptr_Time_String,
		"(*Time).Sub":              method_ptr_Time_Sub,
		"(*Time).Truncate":         method_ptr_Time_Truncate,
		"(*Time).UTC":              method_ptr_Time_UTC,
		"(*Time).Unix":             method_ptr_Time_Unix,
		"(*Time).UnixMicro":        method_ptr_Time_UnixMicro,
		"(*Time).UnixMilli":        method_ptr_Time_UnixMilli,
		"(*Time).UnixNano":         method_ptr_Time_UnixNano,
		"(*Time).UnmarshalBinary":  method_ptr_Time_UnmarshalBinary,
		"(*Time).UnmarshalJSON":    method_ptr_Time_UnmarshalJSON,
		"(*Time).UnmarshalText":    method_ptr_Time_UnmarshalText,
		"(*Time).Weekday":          method_ptr_Time_Weekday,
		"(*Time).Year":             method_ptr_Time_Year,
		"(*Time).YearDay":          method_ptr_Time_YearDay,
		"(*Timer).Reset":           method_ptr_Timer_Reset,
		"(*Timer).Stop":            method_ptr_Timer_Stop,
		"(*Weekday).String":        method_ptr_Weekday_String,
		"(Duration).Abs":           method_Duration_Abs,
		"(Duration).Hours":         method_Duration_Hours,
		"(Duration).Microseconds":  method_Duration_Microseconds,
		"(Duration).Milliseconds":  method_Duration_Milliseconds,
		"(Duration).Minutes":       method_Duration_Minutes,
		"(Duration).Nanoseconds":   method_Duration_Nanoseconds,
		"(Duration).Round":         method_Duration_Round,
		"(Duration).Seconds":       method_Duration_Seconds,
		"(Duration).String":        method_Duration_String,
		"(Duration).Truncate":      method_Duration_Truncate,
		"(Month).String":           method_Month_String,
		"(Time).Add":               method_Time_Add,
		"(Time).AddDate":           method_Time_AddDate,
		"(Time).After":             method_Time_After,
		"(Time).AppendFormat":      method_Time_AppendFormat,
		"(Time).Before":            method_Time_Before,
		"(Time).Compare":           method_Time_Compare,
		"(Time).Day":               method_Time_Day,
		"(Time).Equal":             method_Time_Equal,
		"(Time).Format":            method_Time_Format,
		"(Time).GoString":          method_Time_GoString,
		"(Time).Hour":              method_Time_Hour,
		"(Time).In":                method_Time_In,
		"(Time).IsDST":             method_Time_IsDST,
		"(Time).IsZero":            method_Time_IsZero,
		"(Time).Local":             method_Time_Local,
		"(Time).Location":          method_Time_Location,
		"(Time).Minute":            method_Time_Minute,
		"(Time).Month":             method_Time_Month,
		"(Time).Nanosecond":        method_Time_Nanosecond,
		"(Time).Round":             method_Time_Round,
		"(Time).Second":            method_Time_Second,
		"(Time).String":            method_Time_String,
		"(Time).Sub":               method_Time_Sub,
		"(Time).Truncate":          method_Time_Truncate,
		"(Time).UTC":               method_Time_UTC,
		"(Time).Unix":              method_Time_Unix,
		"(Time).UnixMicro":         method_Time_UnixMicro,
		"(Time).UnixMilli":         method_Time_UnixMilli,
		"(Time).UnixNano":          method_Time_UnixNano,
		"(Time).Weekday":           method_Time_Weekday,
		"(Time).Year":              method_Time_Year,
		"(Time).YearDay":           method_Time_YearDay,
		"(Weekday).String":         method_Weekday_String,
		"After":                    func_After,
		"AfterFunc":                func_AfterFunc,
		"Date":                     func_Date,
		"FixedZone":                func_FixedZone,
		"NewTicker":                func_NewTicker,
		"NewTimer":                 func_NewTimer,
		"Now":                      func_Now,
		"Since":                    func_Since,
		"Sleep":                    func_Sleep,
		"Tick":                     func_Tick,
		"Unix":                     func_Unix,
		"UnixMicro":                func_UnixMicro,
		"UnixMilli":                func_UnixMilli,
		"Until":                    func_Until,
	})
}

func func_After(ctx reg.DirectCallContext) {
	ctx.SetResult(q.After(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func func_AfterFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AfterFunc(reg.DirectCallArg[q.Duration](ctx, 0), reg.DirectCallArg[func()](ctx, 1)))
}

func func_Date(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Date(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[q.Month](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[int](ctx, 4), reg.DirectCallArg[int](ctx, 5), reg.DirectCallArg[int](ctx, 6), reg.DirectCallArg[*q.Location](ctx, 7)))
}

func method_Duration_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Abs(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Abs(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Hours(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Hours(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Hours(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Hours(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Microseconds(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Microseconds(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Microseconds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Microseconds(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Milliseconds(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Milliseconds(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Milliseconds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Milliseconds(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Minutes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Minutes(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Minutes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Minutes(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Nanoseconds(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Nanoseconds(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Nanoseconds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Nanoseconds(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Round(reg.DirectCallArg[q.Duration](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Duration_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Round(reg.DirectCallArg[*q.Duration](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_Duration_Seconds(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Seconds(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_Seconds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Seconds(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.String(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Duration_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).String(reg.DirectCallArg[*q.Duration](ctx, 0)))
}

func method_Duration_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration.Truncate(reg.DirectCallArg[q.Duration](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Duration_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Duration).Truncate(reg.DirectCallArg[*q.Duration](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func func_FixedZone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FixedZone(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Location_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Location).String(reg.DirectCallArg[*q.Location](ctx, 0)))
}

func method_Month_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Month.String(reg.DirectCallArg[q.Month](ctx, 0)))
}

func method_ptr_Month_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Month).String(reg.DirectCallArg[*q.Month](ctx, 0)))
}

func func_NewTicker(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTicker(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func func_NewTimer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTimer(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func func_Now(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Now())
}

func method_ptr_ParseError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Error(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func func_Since(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Since(reg.DirectCallArg[q.Time](ctx, 0)))
}

func func_Sleep(ctx reg.DirectCallContext) {
	q.Sleep(reg.DirectCallArg[q.Duration](ctx, 0))
}

func func_Tick(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tick(reg.DirectCallArg[q.Duration](ctx, 0)))
}

func method_ptr_Ticker_Reset(ctx reg.DirectCallContext) {
	(*q.Ticker).Reset(reg.DirectCallArg[*q.Ticker](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1))
}

func method_ptr_Ticker_Stop(ctx reg.DirectCallContext) {
	(*q.Ticker).Stop(reg.DirectCallArg[*q.Ticker](ctx, 0))
}

func method_Time_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Add(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Time_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Add(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_Time_AddDate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.AddDate(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_Time_AddDate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).AddDate(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_Time_After(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.After(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_ptr_Time_After(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).After(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_Time_AppendFormat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.AppendFormat(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Time_AppendFormat(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).AppendFormat(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_Time_Before(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Before(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_ptr_Time_Before(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Before(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_Time_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Compare(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_ptr_Time_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Compare(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_Time_Day(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Day(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Day(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Day(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Equal(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_ptr_Time_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Equal(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_Time_Format(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Format(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Time_Format(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Format(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Time_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.GoString(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).GoString(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_ptr_Time_GobDecode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).GobDecode(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_Time_Hour(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Hour(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Hour(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Hour(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_In(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.In(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[*q.Location](ctx, 1)))
}

func method_ptr_Time_In(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).In(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[*q.Location](ctx, 1)))
}

func method_Time_IsDST(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.IsDST(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_IsDST(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).IsDST(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.IsZero(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).IsZero(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Local(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Local(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Local(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Local(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Location(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Location(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Location(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Location(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Minute(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Minute(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Minute(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Minute(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Month(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Month(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Month(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Month(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Nanosecond(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Nanosecond(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Nanosecond(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Nanosecond(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Round(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Time_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Round(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_Time_Second(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Second(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Second(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Second(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.String(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).String(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Sub(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_ptr_Time_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Sub(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Time](ctx, 1)))
}

func method_Time_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Truncate(reg.DirectCallArg[q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Time_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Truncate(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_Time_UTC(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.UTC(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_UTC(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UTC(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Unix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Unix(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Unix(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Unix(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_UnixMicro(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.UnixMicro(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_UnixMicro(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnixMicro(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_UnixMilli(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.UnixMilli(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_UnixMilli(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnixMilli(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_UnixNano(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.UnixNano(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_UnixNano(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnixNano(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_ptr_Time_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnmarshalBinary(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Time_UnmarshalJSON(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnmarshalJSON(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Time_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).UnmarshalText(reg.DirectCallArg[*q.Time](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_Time_Weekday(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Weekday(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Weekday(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Weekday(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_Year(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.Year(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_Year(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).Year(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_Time_YearDay(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Time.YearDay(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_ptr_Time_YearDay(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Time).YearDay(reg.DirectCallArg[*q.Time](ctx, 0)))
}

func method_ptr_Timer_Reset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Timer).Reset(reg.DirectCallArg[*q.Timer](ctx, 0), reg.DirectCallArg[q.Duration](ctx, 1)))
}

func method_ptr_Timer_Stop(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Timer).Stop(reg.DirectCallArg[*q.Timer](ctx, 0)))
}

func func_Unix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unix(reg.DirectCallArg[int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_UnixMicro(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnixMicro(reg.DirectCallArg[int64](ctx, 0)))
}

func func_UnixMilli(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnixMilli(reg.DirectCallArg[int64](ctx, 0)))
}

func func_Until(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Until(reg.DirectCallArg[q.Time](ctx, 0)))
}

func method_Weekday_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Weekday.String(reg.DirectCallArg[q.Weekday](ctx, 0)))
}

func method_ptr_Weekday_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Weekday).String(reg.DirectCallArg[*q.Weekday](ctx, 0)))
}
