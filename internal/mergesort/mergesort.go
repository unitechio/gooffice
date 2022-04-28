package mergesort

func MergeSort(array []float64) []float64 {
	if len(array) <= 1 {
		_e := make([]float64, len(array))
		copy(_e, array)
		return _e
	}
	_g := len(array) / 2
	_a := MergeSort(array[:_g])
	_b := MergeSort(array[_g:])
	_d := make([]float64, len(array))
	_dd := 0
	_ad := 0
	_fg := 0
	for _ad < len(_a) && _fg < len(_b) {
		if _a[_ad] <= _b[_fg] {
			_d[_dd] = _a[_ad]
			_ad++
		} else {
			_d[_dd] = _b[_fg]
			_fg++
		}
		_dd++
	}
	for _ad < len(_a) {
		_d[_dd] = _a[_ad]
		_ad++
		_dd++
	}
	for _fg < len(_b) {
		_d[_dd] = _b[_fg]
		_fg++
		_dd++
	}
	return _d
}
