package clause

import (
	"math/rand"
	"time"

	"inspection-war-game/internal/models"
)

// SeedData generates mock clause data for testing and development
func SeedData(clauses []models.Clause) *ClauseDatabase {
	if clauses == nil {
		clauses = generateDefaultSeedClauses()
	}
	return &ClauseDatabase{
		Version:  "2022",
		Name:     "三级医院评审标准（2022年版）- 模拟数据",
		Chapters: getDefaultChapters(),
		clauses:  clauses,
	}
}

// generateDefaultSeedClauses generates 56 mock clauses covering main chapters
func generateDefaultSeedClauses() []models.Clause {
	return []models.Clause{
		// 第一章 医院资质管理
		{ID: "1.1.1", Name: "依法取得《医疗机构执业许可证》", Category: "依法执业", Chapter: "第一章", IsCore: true, HistoryRate: 0.98},
		{ID: "1.1.2", Name: "诊疗科目与实际服务范围一致", Category: "依法执业", Chapter: "第一章", IsCore: true, HistoryRate: 0.95},
		{ID: "1.1.3", Name: "医务人员持证上岗", Category: "依法执业", Chapter: "第一章", IsCore: true, HistoryRate: 0.97},
		{ID: "1.2.1", Name: "床位设置符合规定", Category: "医疗机构设置", Chapter: "第一章", IsCore: false, HistoryRate: 0.92},
		{ID: "1.2.2", Name: "科室设置完整合理", Category: "医疗机构设置", Chapter: "第一章", IsCore: false, HistoryRate: 0.88},
		{ID: "1.3.1", Name: "定期申请等级变更或校验", Category: "等级变更", Chapter: "第一章", IsCore: true, HistoryRate: 0.85},

		// 第二章 医院服务管理 - 患者安全
		{ID: "2.1.1", Name: "患者身份识别制度完善", Category: "患者安全", Chapter: "第二章", IsCore: true, HistoryRate: 0.96},
		{ID: "2.1.2", Name: "手术安全核查制度落实", Category: "患者安全", Chapter: "第二章", IsCore: true, HistoryRate: 0.94},
		{ID: "2.1.3", Name: "用药安全管理制度", Category: "患者安全", Chapter: "第二章", IsCore: true, HistoryRate: 0.93},
		{ID: "2.1.4", Name: "危急值报告制度", Category: "患者安全", Chapter: "第二章", IsCore: true, HistoryRate: 0.91},

		// 第二章 医院服务管理 - 医疗质量
		{ID: "2.2.1", Name: "医疗质量管理组织健全", Category: "医疗质量", Chapter: "第二章", IsCore: true, HistoryRate: 0.89},
		{ID: "2.2.2", Name: "病历质量管理制度", Category: "医疗质量", Chapter: "第二章", IsCore: true, HistoryRate: 0.82},
		{ID: "2.2.3", Name: "医疗质量安全预警机制", Category: "医疗质量", Chapter: "第二章", IsCore: false, HistoryRate: 0.78},
		{ID: "2.2.4", Name: "单病种质量管理制度", Category: "医疗质量", Chapter: "第二章", IsCore: false, HistoryRate: 0.75},
		{ID: "2.2.5", Name: "临床路径管理覆盖率", Category: "医疗质量", Chapter: "第二章", IsCore: false, HistoryRate: 0.72},

		// 第二章 医院服务管理 - 护理管理
		{ID: "2.3.1", Name: "护理组织管理体系", Category: "护理管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.90},
		{ID: "2.3.2", Name: "护理人员配置符合标准", Category: "护理管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.87},
		{ID: "2.3.3", Name: "护理核心制度落实", Category: "护理管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.85},

		// 第二章 医院服务管理 - 药事管理
		{ID: "2.4.1", Name: "药事管理组织健全", Category: "药事管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.92},
		{ID: "2.4.2", Name: "处方点评制度落实", Category: "药事管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.80},
		{ID: "2.4.3", Name: "抗菌药物分级管理", Category: "药事管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.76},
		{ID: "2.4.4", Name: "麻醉药品和精神药品管理", Category: "药事管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.88},

		// 第二章 医院服务管理 - 临床检验
		{ID: "2.5.1", Name: "检验科室内质控体系", Category: "临床检验", Chapter: "第二章", IsCore: true, HistoryRate: 0.86},
		{ID: "2.5.2", Name: "室间质评成绩合格", Category: "临床检验", Chapter: "第二章", IsCore: true, HistoryRate: 0.84},
		{ID: "2.5.3", Name: "检验报告时限符合要求", Category: "临床检验", Chapter: "第二章", IsCore: false, HistoryRate: 0.79},

		// 第二章 医院服务管理 - 医学影像
		{ID: "2.6.1", Name: "医学影像质量管理制度", Category: "医学影像", Chapter: "第二章", IsCore: true, HistoryRate: 0.83},
		{ID: "2.6.2", Name: "影像资料保存完整性", Category: "医学影像", Chapter: "第二章", IsCore: false, HistoryRate: 0.77},
		{ID: "2.6.3", Name: "放射防护管理", Category: "医学影像", Chapter: "第二章", IsCore: true, HistoryRate: 0.81},

		// 第二章 医院服务管理 - 输血管理
		{ID: "2.7.1", Name: "输血科设置符合要求", Category: "输血管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.89},
		{ID: "2.7.2", Name: "输血前检查制度", Category: "输血管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.93},
		{ID: "2.7.3", Name: "输血不良反应处理预案", Category: "输血管理", Chapter: "第二章", IsCore: false, HistoryRate: 0.74},

		// 第二章 医院服务管理 - 医院感染管理
		{ID: "2.8.1", Name: "医院感染管理组织健全", Category: "医院感染管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.91},
		{ID: "2.8.2", Name: "感染监测体系覆盖全院", Category: "医院感染管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.85},
		{ID: "2.8.3", Name: "消毒隔离制度落实", Category: "医院感染管理", Chapter: "第二章", IsCore: true, HistoryRate: 0.82},
		{ID: "2.8.4", Name: "医疗废物管理规范", Category: "医院感染管理", Chapter: "第二章", IsCore: false, HistoryRate: 0.88},

		// 第三章 医院运营管理 - 人力资源
		{ID: "3.1.1", Name: "人力资源配置规划", Category: "人力资源", Chapter: "第三章", IsCore: true, HistoryRate: 0.84},
		{ID: "3.1.2", Name: "卫生技术人员配置达标", Category: "人力资源", Chapter: "第三章", IsCore: true, HistoryRate: 0.86},
		{ID: "3.1.3", Name: "继续教育与培训制度", Category: "人力资源", Chapter: "第三章", IsCore: false, HistoryRate: 0.71},

		// 第三章 医院运营管理 - 财务审计
		{ID: "3.2.1", Name: "财务管理制度健全", Category: "财务审计", Chapter: "第三章", IsCore: true, HistoryRate: 0.90},
		{ID: "3.2.2", Name: "预算管理执行到位", Category: "财务审计", Chapter: "第三章", IsCore: false, HistoryRate: 0.76},
		{ID: "3.2.3", Name: "内部审计制度完善", Category: "财务审计", Chapter: "第三章", IsCore: false, HistoryRate: 0.73},

		// 第三章 医院运营管理 - 后勤保障
		{ID: "3.3.1", Name: "后勤服务保障体系", Category: "后勤保障", Chapter: "第三章", IsCore: false, HistoryRate: 0.80},
		{ID: "3.3.2", Name: "食品安全管理", Category: "后勤保障", Chapter: "第三章", IsCore: false, HistoryRate: 0.69},

		// 第三章 医院运营管理 - 设备设施
		{ID: "3.4.1", Name: "医疗设备管理制度", Category: "设备设施", Chapter: "第三章", IsCore: true, HistoryRate: 0.87},
		{ID: "3.4.2", Name: "特种设备定期检验", Category: "设备设施", Chapter: "第三章", IsCore: true, HistoryRate: 0.83},
		{ID: "3.4.3", Name: "医学装备使用维护", Category: "设备设施", Chapter: "第三章", IsCore: false, HistoryRate: 0.75},

		// 第三章 医院运营管理 - 信息系统
		{ID: "3.5.1", Name: "信息系统建设规划", Category: "信息系统", Chapter: "第三章", IsCore: true, HistoryRate: 0.78},
		{ID: "3.5.2", Name: "网络安全管理措施", Category: "信息系统", Chapter: "第三章", IsCore: true, HistoryRate: 0.72},
		{ID: "3.5.3", Name: "数据备份与灾难恢复", Category: "信息系统", Chapter: "第三章", IsCore: false, HistoryRate: 0.68},

		// 第四章 综合管理 - 党建文化
		{ID: "4.1.1", Name: "党建工作制度完善", Category: "党建文化", Chapter: "第四章", IsCore: true, HistoryRate: 0.91},
		{ID: "4.1.2", Name: "医院文化建设", Category: "党建文化", Chapter: "第四章", IsCore: false, HistoryRate: 0.65},

		// 第四章 综合管理 - 绩效考核
		{ID: "4.2.1", Name: "绩效考核体系科学", Category: "绩效考核", Chapter: "第四章", IsCore: true, HistoryRate: 0.77},
		{ID: "4.2.2", Name: "绩效工资分配合理", Category: "绩效考核", Chapter: "第四章", IsCore: false, HistoryRate: 0.70},

		// 第四章 综合管理 - 应急预案
		{ID: "4.3.1", Name: "应急预案体系完整", Category: "应急预案", Chapter: "第四章", IsCore: true, HistoryRate: 0.83},
		{ID: "4.3.2", Name: "应急演练定期开展", Category: "应急预案", Chapter: "第四章", IsCore: false, HistoryRate: 0.66},
		{ID: "4.3.3", Name: "消防安全管理到位", Category: "应急预案", Chapter: "第四章", IsCore: true, HistoryRate: 0.85},

		// 第四章 综合管理 - 安全生产
		{ID: "4.4.1", Name: "安全生产责任制落实", Category: "安全生产", Chapter: "第四章", IsCore: true, HistoryRate: 0.88},
	}
}

// getDefaultChapters returns the default chapter structure
func getDefaultChapters() []Chapter {
	return []Chapter{
		{ID: "第一章", Name: "医院资质管理", Categories: []string{"依法执业", "医疗机构设置", "等级变更"}},
		{ID: "第二章", Name: "医院服务管理", Categories: []string{"患者安全", "医疗质量", "护理管理", "药事管理", "临床检验", "医学影像", "输血管理", "医院感染管理"}},
		{ID: "第三章", Name: "医院运营管理", Categories: []string{"人力资源", "财务审计", "后勤保障", "设备设施", "信息系统"}},
		{ID: "第四章", Name: "综合管理", Categories: []string{"党建文化", "绩效考核", "应急预案", "安全生产"}},
	}
}

// GenerateRandomSubset returns a random subset of clauses
func GenerateRandomSubset(clauses []models.Clause, count int, seed int64) []models.Clause {
	if count >= len(clauses) {
		return clauses
	}

	r := rand.New(rand.NewSource(seed))
	result := make([]models.Clause, count)
	indices := r.Perm(len(clauses))
	for i, idx := range indices[:count] {
		result[i] = clauses[idx]
	}
	return result
}

// ShuffleWithSeed shuffles clauses using Fisher-Yates algorithm with seed
func ShuffleWithSeed(clauses []models.Clause, seed int64) []models.Clause {
	r := rand.New(rand.NewSource(seed))
	result := make([]models.Clause, len(clauses))
	indices := r.Perm(len(clauses))
	for i, idx := range indices {
		result[i] = clauses[idx]
	}
	return result
}

// SeedRandom initializes random seed (for testing reproducibility)
func SeedRandom(seed int64) {
	rand.Seed(seed)
}

// TimeNowSeed returns current time as random seed
func TimeNowSeed() int64 {
	return time.Now().UnixNano()
}
