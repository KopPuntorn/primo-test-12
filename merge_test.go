package main 

import (
	"reflect"
	"testing" 
)


func TestMerge(t *testing.T) { 

	tests := []struct { 
		name         string 
		collection_1 []int  
		collection_2 []int  
		collection_3 []int  
		want         []int  
	}{ 
		{ 
			name:         "Standard Case",                
			collection_1: []int{10, 5, 1},                
			collection_2: []int{2, 4, 8},                
			collection_3: []int{3, 6, 9},                
			want:         []int{1, 2, 3, 4, 5, 6, 8, 9, 10},
		},
		{ 
			name:         "Empty Collection Case", 
			collection_1: []int{5, 3},              
			collection_2: []int{},                 
			collection_3: []int{1, 7},              
			want:         []int{1, 3, 5, 7},        
		},
		{ 
			name:         "Duplicate Values Case",    
			collection_1: []int{5, 5, 2},             
			collection_2: []int{1, 2, 5},             
			collection_3: []int{0, 5, 10},            
			want:         []int{0, 1, 2, 2, 5, 5, 5, 5, 10}, 
		},
	}

	
	for _, tt := range tests { 
		t.Run(tt.name, func(t *testing.T) { 
			got := Merge(tt.collection_1, tt.collection_2, tt.collection_3) 
			if !reflect.DeepEqual(got, tt.want) {                          
				t.Errorf("Merge() = %v, want %v", got, tt.want) 
			}
		})
	}
}
