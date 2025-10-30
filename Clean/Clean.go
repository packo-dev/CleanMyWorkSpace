package Clean

// CleanWorkSpace parcourt le workspace et remplace toutes les cellules par nil.
func CleanWorkSpace(workspace *[][]*string) *[][]*string {
	for i := range *workspace {
		for j := range (*workspace)[i] {
			(*workspace)[i][j] = nil
		}
	}
	return workspace
}
