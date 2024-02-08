package mergesort

func MergeSort(array []float64) []float64 {
	if len(array) <= 1 {
		_b := make([]float64, len(array))
		copy(_b, array)
		return _b
	}
	_d := len(array) / 2
	_bd := MergeSort(array[:_d])
	_ed := MergeSort(array[_d:])
	_bc := make([]float64, len(array))
	_g := 0
	_f := 0
	_eb := 0
	for _f < len(_bd) && _eb < len(_ed) {
		if _bd[_f] <= _ed[_eb] {
			_bc[_g] = _bd[_f]
			_f++
		} else {
			_bc[_g] = _ed[_eb]
			_eb++
		}
		_g++
	}
	for _f < len(_bd) {
		_bc[_g] = _bd[_f]
		_f++
		_g++
	}
	for _eb < len(_ed) {
		_bc[_g] = _ed[_eb]
		_eb++
		_g++
	}
	return _bc
}
