package teststyle

import "flag"

func registerFlags(fs *flag.FlagSet, s *Settings) {
	registerPatternRuleFlags(fs, keyName, &s.Name, "regexp that test names must match")
	registerPatternRuleFlags(fs, keyGWT, &s.GWT, "regexp for comment text that marks given, when or then")
	registerPatternRuleFlags(fs, keyWantErr, &s.WantErr, "regexp for table field names that hold the expected error")
	registerRuleFlags(fs, keyNoBranch, &s.NoBranch)
	registerRuleFlags(fs, keyErrorAssert, &s.ErrorAssert)
	registerRuleFlags(fs, keyDupCase, &s.DupCase)
}

func registerRuleFlags(fs *flag.FlagSet, key string, r *Rule) {
	fs.BoolVar(&r.Enabled, key+"."+keyEnabled, r.Enabled, "enable the "+key+" check")
}

func registerPatternRuleFlags(fs *flag.FlagSet, key string, r *PatternRule, usage string) {
	registerRuleFlags(fs, key, &r.Rule)
	fs.StringVar(&r.Pattern, key+"."+keyPattern, r.Pattern, usage)
}
