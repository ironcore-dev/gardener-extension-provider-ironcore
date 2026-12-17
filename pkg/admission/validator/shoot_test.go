// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package validator_test

import (
	"context"

	extensionswebhook "github.com/gardener/gardener/extensions/pkg/webhook"
	"github.com/gardener/gardener/pkg/apis/core"
	coreinstall "github.com/gardener/gardener/pkg/apis/core/install"
	gardencorev1beta1 "github.com/gardener/gardener/pkg/apis/core/v1beta1"
	securityinstall "github.com/gardener/gardener/pkg/apis/security/install"
	"github.com/gardener/gardener/pkg/utils/test"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	fakeclient "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ironcore-dev/gardener-extension-provider-ironcore/pkg/admission/validator"
	ironcoreinstall "github.com/ironcore-dev/gardener-extension-provider-ironcore/pkg/apis/ironcore/install"
)

var _ = Describe("Validating webhook", func() {
	It("should build when the scheme includes CredentialsBinding", func() {
		scheme := admissionScheme()
		securityinstall.Install(scheme)
		mgr := &fakeMgr{FakeManager: &test.FakeManager{
			Scheme: scheme,
			Client: fakeclient.NewClientBuilder().WithScheme(scheme).Build(),
		}}

		webhook, err := validator.New(mgr)
		Expect(err).NotTo(HaveOccurred())
		Expect(webhook).NotTo(BeNil())
	})
})

var _ = Describe("Shoot validator", func() {
	Describe("#Validate", func() {
		const cloudProfileName = "ironcore"

		var (
			ctx            = context.Background()
			scheme         *runtime.Scheme
			shootValidator extensionswebhook.Validator
			shoot          *core.Shoot
		)

		BeforeEach(func() {
			scheme = admissionScheme()
			shoot = ironcoreShoot(cloudProfileName)
		})

		newValidator := func(objects ...client.Object) extensionswebhook.Validator {
			fakeClient := fakeclient.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
			mgr := &fakeMgr{FakeManager: &test.FakeManager{
				Client: fakeClient,
				Scheme: scheme,
			}}
			return validator.NewShootValidator(mgr)
		}

		It("should return err when obj is not a Shoot", func() {
			shootValidator = newValidator()
			err := shootValidator.Validate(ctx, &corev1.Secret{}, nil)
			Expect(err).To(MatchError("wrong object type *v1.Secret"))
		})

		It("should return err when oldObj is not a Shoot", func() {
			shootValidator = newValidator()
			err := shootValidator.Validate(ctx, shoot, &corev1.Secret{})
			Expect(err).To(MatchError("wrong object type *v1.Secret for old object"))
		})

		It("should return err when infrastructureConfig is missing", func() {
			shoot.Spec.Provider.InfrastructureConfig = nil
			shootValidator = newValidator()
			err := shootValidator.Validate(ctx, shoot, nil)
			Expect(err).To(MatchError(ContainSubstring("infrastructureConfig must be set for ironcore shoots")))
		})

		It("should return err when the CloudProfile does not exist", func() {
			shootValidator = newValidator()
			err := shootValidator.Validate(ctx, shoot, nil)
			Expect(err).To(MatchError(ContainSubstring("not found")))
		})

		It("should return err when the CloudProfile has no providerConfig", func() {
			shootValidator = newValidator(&gardencorev1beta1.CloudProfile{
				ObjectMeta: metav1.ObjectMeta{Name: cloudProfileName},
			})
			err := shootValidator.Validate(ctx, shoot, nil)
			Expect(err).To(MatchError(`providerConfig is not given for cloud profile "ironcore"`))
		})

		It("should return err when updating and the CloudProfile has no providerConfig", func() {
			shootValidator = newValidator(&gardencorev1beta1.CloudProfile{
				ObjectMeta: metav1.ObjectMeta{Name: cloudProfileName},
			})
			err := shootValidator.Validate(ctx, shoot, shoot.DeepCopy())
			Expect(err).To(MatchError(`providerConfig is not given for cloud profile "ironcore"`))
		})
	})
})

func admissionScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()
	coreinstall.Install(scheme)
	utilruntime.Must(gardencorev1beta1.AddToScheme(scheme))
	utilruntime.Must(ironcoreinstall.AddToScheme(scheme))
	return scheme
}

func ironcoreShoot(cloudProfileName string) *core.Shoot {
	config := []byte(`{"apiVersion":"ironcore.provider.extensions.gardener.cloud/v1alpha1","kind":"InfrastructureConfig"}`)
	controlPlane := []byte(`{"apiVersion":"ironcore.provider.extensions.gardener.cloud/v1alpha1","kind":"ControlPlaneConfig"}`)
	return &core.Shoot{
		Spec: core.ShootSpec{
			CloudProfile: &core.CloudProfileReference{Kind: "CloudProfile", Name: cloudProfileName},
			Provider: core.Provider{
				InfrastructureConfig: &runtime.RawExtension{Raw: config},
				ControlPlaneConfig:   &runtime.RawExtension{Raw: controlPlane},
			},
		},
	}
}
