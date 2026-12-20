package main

// numberOfIslands counts connected groups of '1' cells in a 2D grid using DFS flood fill.
func numberOfIslands(grid [][]rune) int{
	if len(grid) == 0 {
		return 0
	}
	m, n := len(grid), len(grid[0])
	count := 0

	for i := range m{
		for j := range n{
			if grid[i][j] == '1'{
				count++
				dfs(grid, i, j)
			}
		}
	}
	return count
}

func dfs(grid [][]rune, i, j int){
	m, n := len(grid), len(grid[0])
	if i < 0 || j < 0 || i >= m || j >= n || grid[i][j] == '0'{
		return
	}
	grid[i][j] = '0'
	dfs(grid, i - 1, j)
	dfs(grid, i, j - 1)
	dfs(grid, i + 1, j)
	dfs(grid, i, j + 1)
}