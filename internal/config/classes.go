package config

// ClassNames maps class IDs to their Chinese names
var ClassNames = map[string]string{
	"2":  "头条",
	"21": "行业",
	"22": "车企",
	"23": "供应链",
	"25": "销量",
	"26": "新能源",
	"27": "智能网联",
	"28": "新技术",
	"29": "高端访谈",
	"32": "国际",
}

// GetClassName returns the Chinese name for a class ID
func GetClassName(classID string) string {
	if name, ok := ClassNames[classID]; ok {
		return name
	}
	return "未知"
}

// GetClassDisplayName returns "ID (Name)" format
func GetClassDisplayName(classID string) string {
	name := GetClassName(classID)
	return classID + "(" + name + ")"
}
