/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package podgroupset

import (
	"context"

	"sigs.k8s.io/structured-merge-diff/v6/fieldpath"

	"k8s.io/apimachinery/pkg/api/operation"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/apiserver/pkg/registry/rest"
	"k8s.io/apiserver/pkg/storage/names"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/kubernetes/pkg/api/legacyscheme"
	"k8s.io/kubernetes/pkg/apis/scheduling"
	"k8s.io/kubernetes/pkg/apis/scheduling/validation"
	"k8s.io/kubernetes/pkg/features"
)

// podGroupSetStrategy implements behavior for PodGroupSet objects.
type podGroupSetStrategy struct {
	runtime.ObjectTyper
	names.NameGenerator
}

// NewStrategy is the default logic that applies when creating and updating PodGroupSet objects.
func NewStrategy() *podGroupSetStrategy {
	return &podGroupSetStrategy{
		legacyscheme.Scheme,
		names.SimpleNameGenerator,
	}
}

func (*podGroupSetStrategy) NamespaceScoped() bool {
	return true
}

// GetResetFields returns the set of fields that get reset by the strategy and
// should not be modified by the user. For a new PodGroupSet that is the status.
func (*podGroupSetStrategy) GetResetFields() map[fieldpath.APIVersion]*fieldpath.Set {
	fields := map[fieldpath.APIVersion]*fieldpath.Set{
		"scheduling.k8s.io/v1alpha2": fieldpath.NewSet(
			fieldpath.MakePathOrDie("status"),
		),
	}

	return fields
}

func (*podGroupSetStrategy) PrepareForCreate(ctx context.Context, obj runtime.Object) {
	podGroupSet := obj.(*scheduling.PodGroupSet)
	// Status must not be set by user on create.
	podGroupSet.Status = scheduling.PodGroupSetStatus{}
	dropDisabledPodGroupSetFields(podGroupSet, nil)
}

func (*podGroupSetStrategy) Validate(ctx context.Context, obj runtime.Object) field.ErrorList {
	podGroupSet := obj.(*scheduling.PodGroupSet)
	allErrs := validation.ValidatePodGroupSet(podGroupSet)
	opts := []string{}
	if utilfeature.DefaultFeatureGate.Enabled(features.TopologyAwareWorkloadScheduling) {
		opts = append(opts, string(features.TopologyAwareWorkloadScheduling))
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.DRAWorkloadResourceClaims) {
		opts = append(opts, string(features.DRAWorkloadResourceClaims))
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.WorkloadAwarePreemption) {
		opts = append(opts, string(features.WorkloadAwarePreemption))
	}
	return rest.ValidateDeclarativelyWithMigrationChecks(ctx, legacyscheme.Scheme, obj, nil, allErrs, operation.Create, rest.WithDeclarativeEnforcement(), rest.WithOptions(opts))
}

func (*podGroupSetStrategy) WarningsOnCreate(ctx context.Context, obj runtime.Object) []string {
	return nil
}

func (*podGroupSetStrategy) Canonicalize(obj runtime.Object) {}

func (*podGroupSetStrategy) AllowCreateOnUpdate() bool {
	return false
}

func (*podGroupSetStrategy) PrepareForUpdate(ctx context.Context, obj, old runtime.Object) {
	newPodGroupSet := obj.(*scheduling.PodGroupSet)
	oldPodGroupSet := old.(*scheduling.PodGroupSet)
	newPodGroupSet.Status = oldPodGroupSet.Status
	dropDisabledPodGroupSetFields(newPodGroupSet, oldPodGroupSet)
}

func (*podGroupSetStrategy) ValidateUpdate(ctx context.Context, obj, old runtime.Object) field.ErrorList {
	newPodGroupSet := obj.(*scheduling.PodGroupSet)
	oldPodGroupSet := old.(*scheduling.PodGroupSet)
	allErrs := validation.ValidatePodGroupSetUpdate(newPodGroupSet, oldPodGroupSet)
	opts := []string{}
	// Declarative validation will always allow fields to remain unchanged, so if any
	// of the fields which are covered by these gates are set, we will not re-validate them
	// (even if the gates are disabled) as long as they do not change values. If a gate
	// is disabled, they will not be allowed to change values.
	if utilfeature.DefaultFeatureGate.Enabled(features.TopologyAwareWorkloadScheduling) {
		opts = append(opts, string(features.TopologyAwareWorkloadScheduling))
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.DRAWorkloadResourceClaims) {
		opts = append(opts, string(features.DRAWorkloadResourceClaims))
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.WorkloadAwarePreemption) {
		opts = append(opts, string(features.WorkloadAwarePreemption))
	}
	return rest.ValidateDeclarativelyWithMigrationChecks(ctx, legacyscheme.Scheme, obj, old, allErrs, operation.Update, rest.WithDeclarativeEnforcement(), rest.WithOptions(opts))
}

func (*podGroupSetStrategy) WarningsOnUpdate(ctx context.Context, obj, old runtime.Object) []string {
	return nil
}

func (*podGroupSetStrategy) AllowUnconditionalUpdate() bool {
	return true
}

type podGroupSetStatusStrategy struct {
	*podGroupSetStrategy
}

// NewStatusStrategy creates a strategy for operating the status object.
func NewStatusStrategy(podGroupSetStrategy *podGroupSetStrategy) *podGroupSetStatusStrategy {
	return &podGroupSetStatusStrategy{podGroupSetStrategy}
}

// GetResetFields returns the set of fields that get reset by the strategy and
// should not be modified by the user. For a status update that is the spec.
func (*podGroupSetStatusStrategy) GetResetFields() map[fieldpath.APIVersion]*fieldpath.Set {
	fields := map[fieldpath.APIVersion]*fieldpath.Set{
		"scheduling.k8s.io/v1alpha2": fieldpath.NewSet(
			fieldpath.MakePathOrDie("metadata"),
			fieldpath.MakePathOrDie("spec"),
		),
	}

	return fields
}

func (*podGroupSetStatusStrategy) PrepareForUpdate(ctx context.Context, obj, old runtime.Object) {
	newPodGroupSet := obj.(*scheduling.PodGroupSet)
	oldPodGroupSet := old.(*scheduling.PodGroupSet)
	newPodGroupSet.Spec = oldPodGroupSet.Spec
	metav1.ResetObjectMetaForStatus(&newPodGroupSet.ObjectMeta, &oldPodGroupSet.ObjectMeta)
	dropDisabledPodGroupSetStatusFields(newPodGroupSet, oldPodGroupSet)
}

func (*podGroupSetStatusStrategy) ValidateUpdate(ctx context.Context, obj, old runtime.Object) field.ErrorList {
	newPodGroupSet := obj.(*scheduling.PodGroupSet)
	oldPodGroupSet := old.(*scheduling.PodGroupSet)
	errs := validation.ValidatePodGroupSetStatusUpdate(newPodGroupSet, oldPodGroupSet)
	return rest.ValidateDeclarativelyWithMigrationChecks(ctx, legacyscheme.Scheme, obj, old, errs, operation.Update, rest.WithDeclarativeEnforcement())
}

// WarningsOnUpdate returns warnings for the given update.
func (*podGroupSetStatusStrategy) WarningsOnUpdate(ctx context.Context, obj, old runtime.Object) []string {
	return nil
}

// dropDisabledPodGroupSetFields removes fields which are covered by a feature gate.
func dropDisabledPodGroupSetFields(podGroupSet, oldPodGroupSet *scheduling.PodGroupSet) {
	var podGroupSetSpec, oldPodGroupSetSpec *scheduling.PodGroupSetSpec
	if podGroupSet != nil {
		podGroupSetSpec = &podGroupSet.Spec
	}
	if oldPodGroupSet != nil {
		oldPodGroupSetSpec = &oldPodGroupSet.Spec
	}
	dropDisabledPodGroupSetSpecFields(podGroupSetSpec, oldPodGroupSetSpec)
}

func dropDisabledPodGroupSetSpecFields(podGroupSetSpec, oldPodGroupSetSpec *scheduling.PodGroupSetSpec) {
}

func dropDisabledPodGroupSetStatusFields(newPodGroupSet, oldPodGroupSet *scheduling.PodGroupSet) {
}
