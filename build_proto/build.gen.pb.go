package build_proto

import (
	"github.com/bazel-contrib/buildtools/v10/build_proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	_ "unsafe"
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.FilesetEntry_SymlinkBehavior instead.
//
//go:fix inline
type FilesetEntry_SymlinkBehavior = build_proto.FilesetEntry_SymlinkBehavior

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/build_proto instead.
//
//go:fix inline
const (
	FilesetEntry_COPY        = build_proto.FilesetEntry_COPY
	FilesetEntry_DEREFERENCE = build_proto.FilesetEntry_DEREFERENCE
)

// Enum value maps for FilesetEntry_SymlinkBehavior.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/build_proto instead.
var (
	//go:linkname FilesetEntry_SymlinkBehavior_name github.com/bazel-contrib/buildtools/v10/build_proto.FilesetEntry_SymlinkBehavior_name
	FilesetEntry_SymlinkBehavior_name map[int32]string
	//go:linkname FilesetEntry_SymlinkBehavior_value github.com/bazel-contrib/buildtools/v10/build_proto.FilesetEntry_SymlinkBehavior_value
	FilesetEntry_SymlinkBehavior_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Discriminator instead.
//
//go:fix inline
type Attribute_Discriminator = build_proto.Attribute_Discriminator

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/build_proto instead.
//
//go:fix inline
const (
	Attribute_INTEGER                      = build_proto.Attribute_INTEGER
	Attribute_STRING                       = build_proto.Attribute_STRING
	Attribute_LABEL                        = build_proto.Attribute_LABEL
	Attribute_OUTPUT                       = build_proto.Attribute_OUTPUT
	Attribute_STRING_LIST                  = build_proto.Attribute_STRING_LIST
	Attribute_LABEL_LIST                   = build_proto.Attribute_LABEL_LIST
	Attribute_OUTPUT_LIST                  = build_proto.Attribute_OUTPUT_LIST
	Attribute_DISTRIBUTION_SET             = build_proto.Attribute_DISTRIBUTION_SET
	Attribute_LICENSE                      = build_proto.Attribute_LICENSE
	Attribute_STRING_DICT                  = build_proto.Attribute_STRING_DICT
	Attribute_FILESET_ENTRY_LIST           = build_proto.Attribute_FILESET_ENTRY_LIST
	Attribute_LABEL_LIST_DICT              = build_proto.Attribute_LABEL_LIST_DICT
	Attribute_STRING_LIST_DICT             = build_proto.Attribute_STRING_LIST_DICT
	Attribute_BOOLEAN                      = build_proto.Attribute_BOOLEAN
	Attribute_TRISTATE                     = build_proto.Attribute_TRISTATE
	Attribute_INTEGER_LIST                 = build_proto.Attribute_INTEGER_LIST
	Attribute_UNKNOWN                      = build_proto.Attribute_UNKNOWN
	Attribute_LABEL_DICT_UNARY             = build_proto.Attribute_LABEL_DICT_UNARY
	Attribute_SELECTOR_LIST                = build_proto.Attribute_SELECTOR_LIST
	Attribute_LABEL_KEYED_STRING_DICT      = build_proto.Attribute_LABEL_KEYED_STRING_DICT
	Attribute_DEPRECATED_STRING_DICT_UNARY = build_proto.Attribute_DEPRECATED_STRING_DICT_UNARY
)

// Enum value maps for Attribute_Discriminator.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/build_proto instead.
var (
	//go:linkname Attribute_Discriminator_name github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Discriminator_name
	Attribute_Discriminator_name map[int32]string
	//go:linkname Attribute_Discriminator_value github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Discriminator_value
	Attribute_Discriminator_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Tristate instead.
//
//go:fix inline
type Attribute_Tristate = build_proto.Attribute_Tristate

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/build_proto instead.
//
//go:fix inline
const (
	Attribute_NO   = build_proto.Attribute_NO
	Attribute_YES  = build_proto.Attribute_YES
	Attribute_AUTO = build_proto.Attribute_AUTO
)

// Enum value maps for Attribute_Tristate.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/build_proto instead.
var (
	//go:linkname Attribute_Tristate_name github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Tristate_name
	Attribute_Tristate_name map[int32]string
	//go:linkname Attribute_Tristate_value github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Tristate_value
	Attribute_Tristate_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Target_Discriminator instead.
//
//go:fix inline
type Target_Discriminator = build_proto.Target_Discriminator

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/build_proto instead.
//
//go:fix inline
const (
	Target_RULE              = build_proto.Target_RULE
	Target_SOURCE_FILE       = build_proto.Target_SOURCE_FILE
	Target_GENERATED_FILE    = build_proto.Target_GENERATED_FILE
	Target_PACKAGE_GROUP     = build_proto.Target_PACKAGE_GROUP
	Target_ENVIRONMENT_GROUP = build_proto.Target_ENVIRONMENT_GROUP
)

// Enum value maps for Target_Discriminator.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/build_proto instead.
var (
	//go:linkname Target_Discriminator_name github.com/bazel-contrib/buildtools/v10/build_proto.Target_Discriminator_name
	Target_Discriminator_name map[int32]string
	//go:linkname Target_Discriminator_value github.com/bazel-contrib/buildtools/v10/build_proto.Target_Discriminator_value
	Target_Discriminator_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.AllowedRuleClassInfo_AllowedRuleClasses instead.
//
//go:fix inline
type AllowedRuleClassInfo_AllowedRuleClasses = build_proto.AllowedRuleClassInfo_AllowedRuleClasses

// Deprecated: Use the identically named constants in github.com/bazel-contrib/buildtools/v10/build_proto instead.
//
//go:fix inline
const (
	AllowedRuleClassInfo_ANY       = build_proto.AllowedRuleClassInfo_ANY
	AllowedRuleClassInfo_SPECIFIED = build_proto.AllowedRuleClassInfo_SPECIFIED
)

// Enum value maps for AllowedRuleClassInfo_AllowedRuleClasses.
//
// Deprecated: Use the identically named variables in github.com/bazel-contrib/buildtools/v10/build_proto instead.
var (
	//go:linkname AllowedRuleClassInfo_AllowedRuleClasses_name github.com/bazel-contrib/buildtools/v10/build_proto.AllowedRuleClassInfo_AllowedRuleClasses_name
	AllowedRuleClassInfo_AllowedRuleClasses_name map[int32]string
	//go:linkname AllowedRuleClassInfo_AllowedRuleClasses_value github.com/bazel-contrib/buildtools/v10/build_proto.AllowedRuleClassInfo_AllowedRuleClasses_value
	AllowedRuleClassInfo_AllowedRuleClasses_value map[string]int32
)

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.License instead.
//
//go:fix inline
type License = build_proto.License

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.StringDictEntry instead.
//
//go:fix inline
type StringDictEntry = build_proto.StringDictEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.LabelDictUnaryEntry instead.
//
//go:fix inline
type LabelDictUnaryEntry = build_proto.LabelDictUnaryEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.LabelListDictEntry instead.
//
//go:fix inline
type LabelListDictEntry = build_proto.LabelListDictEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.LabelKeyedStringDictEntry instead.
//
//go:fix inline
type LabelKeyedStringDictEntry = build_proto.LabelKeyedStringDictEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.StringListDictEntry instead.
//
//go:fix inline
type StringListDictEntry = build_proto.StringListDictEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.FilesetEntry instead.
//
//go:fix inline
type FilesetEntry = build_proto.FilesetEntry

// Default values for FilesetEntry fields.
//
// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Default_FilesetEntry_SymlinkBehavior instead.
//
//go:fix inline
const Default_FilesetEntry_SymlinkBehavior = build_proto.Default_FilesetEntry_SymlinkBehavior

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute instead.
//
//go:fix inline
type Attribute = build_proto.Attribute

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Rule instead.
//
//go:fix inline
type Rule = build_proto.Rule

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.ConfiguredRuleInput instead.
//
//go:fix inline
type ConfiguredRuleInput = build_proto.ConfiguredRuleInput

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.RuleSummary instead.
//
//go:fix inline
type RuleSummary = build_proto.RuleSummary

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.PackageGroup instead.
//
//go:fix inline
type PackageGroup = build_proto.PackageGroup

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.EnvironmentGroup instead.
//
//go:fix inline
type EnvironmentGroup = build_proto.EnvironmentGroup

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.SourceFile instead.
//
//go:fix inline
type SourceFile = build_proto.SourceFile

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.GeneratedFile instead.
//
//go:fix inline
type GeneratedFile = build_proto.GeneratedFile

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Target instead.
//
//go:fix inline
type Target = build_proto.Target

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.QueryResult instead.
//
//go:fix inline
type QueryResult = build_proto.QueryResult

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.AllowedRuleClassInfo instead.
//
//go:fix inline
type AllowedRuleClassInfo = build_proto.AllowedRuleClassInfo

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.AttributeDefinition instead.
//
//go:fix inline
type AttributeDefinition = build_proto.AttributeDefinition

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.AttributeValue instead.
//
//go:fix inline
type AttributeValue = build_proto.AttributeValue

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.RuleDefinition instead.
//
//go:fix inline
type RuleDefinition = build_proto.RuleDefinition

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.BuildLanguage instead.
//
//go:fix inline
type BuildLanguage = build_proto.BuildLanguage

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_SelectorEntry instead.
//
//go:fix inline
type Attribute_SelectorEntry = build_proto.Attribute_SelectorEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_Selector instead.
//
//go:fix inline
type Attribute_Selector = build_proto.Attribute_Selector

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.Attribute_SelectorList instead.
//
//go:fix inline
type Attribute_SelectorList = build_proto.Attribute_SelectorList

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.AttributeValue_DictEntry instead.
//
//go:fix inline
type AttributeValue_DictEntry = build_proto.AttributeValue_DictEntry

// Deprecated: Use github.com/bazel-contrib/buildtools/v10/build_proto.File_build_proto_build_proto instead.
//
//go:linkname File_build_proto_build_proto github.com/bazel-contrib/buildtools/v10/build_proto.File_build_proto_build_proto
var File_build_proto_build_proto protoreflect.FileDescriptor
