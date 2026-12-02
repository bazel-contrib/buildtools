package buildtools_test

import (
	"testing"

	v10_api_proto "github.com/bazel-contrib/buildtools/v10/api_proto"
	v10_build "github.com/bazel-contrib/buildtools/v10/build"
	v10_build_proto "github.com/bazel-contrib/buildtools/v10/build_proto"
	v10_config "github.com/bazel-contrib/buildtools/v10/config"
	v10_deps_proto "github.com/bazel-contrib/buildtools/v10/deps_proto"
	v10_edit "github.com/bazel-contrib/buildtools/v10/edit"
	v10_extra_actions_base_proto "github.com/bazel-contrib/buildtools/v10/extra_actions_base_proto"
	v10_file "github.com/bazel-contrib/buildtools/v10/file"
	v10_lang "github.com/bazel-contrib/buildtools/v10/lang"
	v10_tables "github.com/bazel-contrib/buildtools/v10/tables"
	v10_warn "github.com/bazel-contrib/buildtools/v10/warn"
	api_proto "github.com/bazelbuild/buildtools/api_proto"
	build "github.com/bazelbuild/buildtools/build"
	build_proto "github.com/bazelbuild/buildtools/build_proto"
	config "github.com/bazelbuild/buildtools/config"
	deps_proto "github.com/bazelbuild/buildtools/deps_proto"
	edit "github.com/bazelbuild/buildtools/edit"
	extra_actions_base_proto "github.com/bazelbuild/buildtools/extra_actions_base_proto"
	file "github.com/bazelbuild/buildtools/file"
	lang "github.com/bazelbuild/buildtools/lang"
	tables "github.com/bazelbuild/buildtools/tables"
	warn "github.com/bazelbuild/buildtools/warn"
)

// TestVariablesAreShared verifies that every exported variable refers to the
// same storage as the corresponding variable in the v10 module, so that writes
// through either module are visible through the other.
func TestVariablesAreShared(t *testing.T) {
	for _, tc := range []struct {
		name    string
		v1, v10 any
	}{
		{"api_proto.Output_Record_Field_ERROR_name", &api_proto.Output_Record_Field_ERROR_name, &v10_api_proto.Output_Record_Field_ERROR_name},
		{"api_proto.Output_Record_Field_ERROR_value", &api_proto.Output_Record_Field_ERROR_value, &v10_api_proto.Output_Record_Field_ERROR_value},
		{"api_proto.File_api_proto_api_proto", &api_proto.File_api_proto_api_proto, &v10_api_proto.File_api_proto_api_proto},
		{"build.DisableRewrites", &build.DisableRewrites, &v10_build.DisableRewrites},
		{"build.AllowSort", &build.AllowSort, &v10_build.AllowSort},
		{"build_proto.FilesetEntry_SymlinkBehavior_name", &build_proto.FilesetEntry_SymlinkBehavior_name, &v10_build_proto.FilesetEntry_SymlinkBehavior_name},
		{"build_proto.FilesetEntry_SymlinkBehavior_value", &build_proto.FilesetEntry_SymlinkBehavior_value, &v10_build_proto.FilesetEntry_SymlinkBehavior_value},
		{"build_proto.Attribute_Discriminator_name", &build_proto.Attribute_Discriminator_name, &v10_build_proto.Attribute_Discriminator_name},
		{"build_proto.Attribute_Discriminator_value", &build_proto.Attribute_Discriminator_value, &v10_build_proto.Attribute_Discriminator_value},
		{"build_proto.Attribute_Tristate_name", &build_proto.Attribute_Tristate_name, &v10_build_proto.Attribute_Tristate_name},
		{"build_proto.Attribute_Tristate_value", &build_proto.Attribute_Tristate_value, &v10_build_proto.Attribute_Tristate_value},
		{"build_proto.Target_Discriminator_name", &build_proto.Target_Discriminator_name, &v10_build_proto.Target_Discriminator_name},
		{"build_proto.Target_Discriminator_value", &build_proto.Target_Discriminator_value, &v10_build_proto.Target_Discriminator_value},
		{"build_proto.AllowedRuleClassInfo_AllowedRuleClasses_name", &build_proto.AllowedRuleClassInfo_AllowedRuleClasses_name, &v10_build_proto.AllowedRuleClassInfo_AllowedRuleClasses_name},
		{"build_proto.AllowedRuleClassInfo_AllowedRuleClasses_value", &build_proto.AllowedRuleClassInfo_AllowedRuleClasses_value, &v10_build_proto.AllowedRuleClassInfo_AllowedRuleClasses_value},
		{"build_proto.File_build_proto_build_proto", &build_proto.File_build_proto_build_proto, &v10_build_proto.File_build_proto_build_proto},
		{"config.DefaultBuildTool", &config.DefaultBuildTool, &v10_config.DefaultBuildTool},
		{"config.BuildToolHelp", &config.BuildToolHelp, &v10_config.BuildToolHelp},
		{"config.ExtraActionFileNameHelp", &config.ExtraActionFileNameHelp, &v10_config.ExtraActionFileNameHelp},
		{"config.DefaultBinDir", &config.DefaultBinDir, &v10_config.DefaultBinDir},
		{"config.DefaultOutputBase", &config.DefaultOutputBase, &v10_config.DefaultOutputBase},
		{"config.DefaultOutputPath", &config.DefaultOutputPath, &v10_config.DefaultOutputPath},
		{"config.DefaultExtraBuildFlags", &config.DefaultExtraBuildFlags, &v10_config.DefaultExtraBuildFlags},
		{"deps_proto.Dependency_Kind_name", &deps_proto.Dependency_Kind_name, &v10_deps_proto.Dependency_Kind_name},
		{"deps_proto.Dependency_Kind_value", &deps_proto.Dependency_Kind_value, &v10_deps_proto.Dependency_Kind_value},
		{"deps_proto.File_deps_proto_deps_proto", &deps_proto.File_deps_proto_deps_proto, &v10_deps_proto.File_deps_proto_deps_proto},
		{"edit.Usage", &edit.Usage, &v10_edit.Usage},
		{"edit.AllCommands", &edit.AllCommands, &v10_edit.AllCommands},
		{"edit.BuildFileNames", &edit.BuildFileNames, &v10_edit.BuildFileNames},
		{"edit.EditFile", &edit.EditFile, &v10_edit.EditFile},
		{"edit.ShortenLabelsFlag", &edit.ShortenLabelsFlag, &v10_edit.ShortenLabelsFlag},
		{"edit.DeleteWithComments", &edit.DeleteWithComments, &v10_edit.DeleteWithComments},
		{"edit.AllRuleFixes", &edit.AllRuleFixes, &v10_edit.AllRuleFixes},
		{"edit.FileLevelFixes", &edit.FileLevelFixes, &v10_edit.FileLevelFixes},
		{"extra_actions_base_proto.E_SpawnInfo_SpawnInfo", &extra_actions_base_proto.E_SpawnInfo_SpawnInfo, &v10_extra_actions_base_proto.E_SpawnInfo_SpawnInfo},
		{"extra_actions_base_proto.E_CppCompileInfo_CppCompileInfo", &extra_actions_base_proto.E_CppCompileInfo_CppCompileInfo, &v10_extra_actions_base_proto.E_CppCompileInfo_CppCompileInfo},
		{"extra_actions_base_proto.E_CppLinkInfo_CppLinkInfo", &extra_actions_base_proto.E_CppLinkInfo_CppLinkInfo, &v10_extra_actions_base_proto.E_CppLinkInfo_CppLinkInfo},
		{"extra_actions_base_proto.E_JavaCompileInfo_JavaCompileInfo", &extra_actions_base_proto.E_JavaCompileInfo_JavaCompileInfo, &v10_extra_actions_base_proto.E_JavaCompileInfo_JavaCompileInfo},
		{"extra_actions_base_proto.E_PythonInfo_PythonInfo", &extra_actions_base_proto.E_PythonInfo_PythonInfo, &v10_extra_actions_base_proto.E_PythonInfo_PythonInfo},
		{"extra_actions_base_proto.File_extra_actions_base_proto_extra_actions_base_proto", &extra_actions_base_proto.File_extra_actions_base_proto_extra_actions_base_proto, &v10_extra_actions_base_proto.File_extra_actions_base_proto_extra_actions_base_proto},
		{"file.ReadFile", &file.ReadFile, &v10_file.ReadFile},
		{"file.WriteFile", &file.WriteFile, &v10_file.WriteFile},
		{"file.WriteFileMode", &file.WriteFileMode, &v10_file.WriteFileMode},
		{"file.OpenReadFile", &file.OpenReadFile, &v10_file.OpenReadFile},
		{"file.DisableSymlinkSafety", &file.DisableSymlinkSafety, &v10_file.DisableSymlinkSafety},
		{"lang.TypeOf", &lang.TypeOf, &v10_lang.TypeOf},
		{"tables.IsLabelArg", &tables.IsLabelArg, &v10_tables.IsLabelArg},
		{"tables.LabelDenylist", &tables.LabelDenylist, &v10_tables.LabelDenylist},
		{"tables.IsListArg", &tables.IsListArg, &v10_tables.IsListArg},
		{"tables.IsSortableListArg", &tables.IsSortableListArg, &v10_tables.IsSortableListArg},
		{"tables.SortableDenylist", &tables.SortableDenylist, &v10_tables.SortableDenylist},
		{"tables.SortableAllowlist", &tables.SortableAllowlist, &v10_tables.SortableAllowlist},
		{"tables.NamePriority", &tables.NamePriority, &v10_tables.NamePriority},
		{"tables.StripLabelLeadingSlashes", &tables.StripLabelLeadingSlashes, &v10_tables.StripLabelLeadingSlashes},
		{"tables.ShortenAbsoluteLabelsToRelative", &tables.ShortenAbsoluteLabelsToRelative, &v10_tables.ShortenAbsoluteLabelsToRelative},
		{"tables.AndroidNativeRules", &tables.AndroidNativeRules, &v10_tables.AndroidNativeRules},
		{"tables.AndroidLoadPath", &tables.AndroidLoadPath, &v10_tables.AndroidLoadPath},
		{"tables.CcLoadPathPrefix", &tables.CcLoadPathPrefix, &v10_tables.CcLoadPathPrefix},
		{"tables.JavaLoadPathPrefix", &tables.JavaLoadPathPrefix, &v10_tables.JavaLoadPathPrefix},
		{"tables.ShellLoadPathPrefix", &tables.ShellLoadPathPrefix, &v10_tables.ShellLoadPathPrefix},
		{"tables.PyNativeRules", &tables.PyNativeRules, &v10_tables.PyNativeRules},
		{"tables.PyLoadPath", &tables.PyLoadPath, &v10_tables.PyLoadPath},
		{"tables.ProtoLoadPathPrefix", &tables.ProtoLoadPathPrefix, &v10_tables.ProtoLoadPathPrefix},
		{"tables.ModuleToLegacyRepoName", &tables.ModuleToLegacyRepoName, &v10_tables.ModuleToLegacyRepoName},
		{"tables.IsModuleOverride", &tables.IsModuleOverride, &v10_tables.IsModuleOverride},
		{"tables.AllowedSymbolLoadLocations", &tables.AllowedSymbolLoadLocations, &v10_tables.AllowedSymbolLoadLocations},
		{"warn.RuleWarningMap", &warn.RuleWarningMap, &v10_warn.RuleWarningMap},
		{"warn.FileWarningMap", &warn.FileWarningMap, &v10_warn.FileWarningMap},
		{"warn.MultiFileWarningMap", &warn.MultiFileWarningMap, &v10_warn.MultiFileWarningMap},
		{"warn.AllWarnings", &warn.AllWarnings, &v10_warn.AllWarnings},
		{"warn.DefaultWarnings", &warn.DefaultWarnings, &v10_warn.DefaultWarnings},
	} {
		if tc.v1 != tc.v10 {
			t.Errorf("%s: v1 and v10 variables have different addresses", tc.name)
		}
	}
}
