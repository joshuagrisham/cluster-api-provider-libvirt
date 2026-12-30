package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	infrav1 "github.com/joshuagrisham/cluster-api-provider-libvirt/api/v1beta2"
)

var _ = Describe("LibvirtMachine Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		libvirtmachine := &infrav1.LibvirtMachine{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind LibvirtMachine")
			err := k8sClient.Get(ctx, typeNamespacedName, libvirtmachine)
			if err != nil && errors.IsNotFound(err) {
				resource := &infrav1.LibvirtMachine{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					// TODO(user): Specify other spec details if needed.
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &infrav1.LibvirtMachine{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance LibvirtMachine")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &LibvirtMachineReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.
		})
	})

	Context("When validating the CPU configuration", func() {
		mode := func(m infrav1.CPUMode) *infrav1.CPUMode { return &m }
		model := func(m string) *string { return &m }

		DescribeTable("cpuMode and cpuModel",
			func(cpuMode *infrav1.CPUMode, cpuModel *string, valid bool) {
				machine := &infrav1.LibvirtMachine{
					ObjectMeta: metav1.ObjectMeta{GenerateName: "cpu-", Namespace: "default"},
					Spec:       infrav1.LibvirtMachineSpec{CPUMode: cpuMode, CPUModel: cpuModel},
				}
				err := k8sClient.Create(context.Background(), machine)
				if !valid {
					Expect(errors.IsInvalid(err)).To(BeTrue(), "expected an invalid error, got: %v", err)
					return
				}
				Expect(err).NotTo(HaveOccurred())
				Expect(k8sClient.Delete(context.Background(), machine)).To(Succeed())

				external := getLibvirtClientMachine(machine)
				if cpuMode != nil {
					Expect(external.CPUMode).To(Equal(string(*cpuMode)))
				} else {
					Expect(external.CPUMode).To(Equal(string(infrav1.CPUModeHostPassthrough)))
				}
				if cpuModel != nil {
					Expect(external.CPUModel).To(Equal(*cpuModel))
				} else {
					Expect(external.CPUModel).To(BeEmpty())
				}
			},
			Entry("accepts neither", nil, nil, true),
			Entry("accepts host-passthrough", mode(infrav1.CPUModeHostPassthrough), nil, true),
			Entry("accepts custom with a model", mode(infrav1.CPUModeCustom), model("Skylake-Client"), true),
			Entry("rejects an unknown mode", mode("bogus"), nil, false),
			Entry("rejects custom without a model", mode(infrav1.CPUModeCustom), nil, false),
			Entry("rejects a model without a mode", nil, model("Skylake-Client"), false),
			Entry("rejects a model with another mode", mode(infrav1.CPUModeHostModel), model("Skylake-Client"), false),
			Entry("rejects a model containing markup", mode(infrav1.CPUModeCustom), model("</model>"), false),
		)
	})
})
