package mill

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// 完成标记须与支路错误对齐：任一并联放料线失败，汇总态不得报“全放料完”。
		// done=false 让上位不再误判单路失败为成功；err 承载首条支路错误。
		return false, fmt.Errorf("%s fanout incomplete: %w", "feedmill", first)
	}
	return true, nil
}
